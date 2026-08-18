package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/ridesync-saas/backend/internal/config"
	"github.com/ridesync-saas/backend/internal/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/net/websocket"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDatabase initializes PostgreSQL connection with PostGIS support using GORM
func InitDatabase(cfg *config.Config) (*gorm.DB, error) {
	// Configure GORM logger based on environment
	var logLevel logger.LogLevel
	if cfg.Environment == "development" {
		logLevel = logger.Info
	} else {
		logLevel = logger.Warn
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	// Get underlying SQL DB for connection pool settings
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("unable to get underlying DB: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Enable PostGIS extension
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS postgis").Error; err != nil {
		return nil, fmt.Errorf("unable to enable PostGIS: %w", err)
	}

	fmt.Println("Successfully connected to PostgreSQL with PostGIS using GORM")
	return db, nil
}

// AutoMigrate runs auto migration for all models
func AutoMigrate(db *gorm.DB) error {
	models := []interface{}{
		&models.User{},
		&models.OrganizerProfile{},
		&models.Subscription{},
		&models.Event{},
		&models.Checkpoint{},
		&models.Participant{},
		&models.Location{},
		&models.Alert{},
		&models.ChatMessage{},
		&models.RefreshToken{},
	}

	for _, model := range models {
		if err := db.AutoMigrate(model); err != nil {
			return fmt.Errorf("failed to migrate %T: %w", model, err)
		}
	}

	fmt.Println("Database auto-migration completed successfully")
	return nil
}

// InitRedis initializes Redis connection
func InitRedis(cfg *config.Config) (*redis.Client, error) {
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("unable to parse Redis URL: %w", err)
	}

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("unable to ping Redis: %w", err)
	}

	fmt.Println("Successfully connected to Redis")
	return client, nil
}

// Hub manages WebSocket connections for real-time updates
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
}

// Client represents a WebSocket client connection
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
	eventID string
	userID string
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}

// BroadcastToEvent sends a message to all clients subscribed to an event
func (h *Hub) BroadcastToEvent(eventID string, message []byte) {
	for client := range h.clients {
		if client.eventID == eventID {
			select {
			case client.send <- message:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

// StoreLocationInRedis caches rider location in Redis for fast access
func StoreLocationInRedis(ctx context.Context, client *redis.Client, participantID uuid.UUID, location *models.Location) error {
	key := fmt.Sprintf("location:%s", participantID.String())
	
	data := map[string]interface{}{
		"latitude":  location.Latitude,
		"longitude": location.Longitude,
		"speed":     location.Speed,
		"heading":   location.Heading,
		"timestamp": location.Timestamp.Unix(),
	}

	// Store as hash with 5-minute TTL (adjustable based on requirements)
	err := client.HSet(ctx, key, data).Err()
	if err != nil {
		return err
	}

	// Set expiration to 5 minutes
	err = client.Expire(ctx, key, 5*time.Minute).Err()
	if err != nil {
		return err
	}

	// Also add to sorted set for event-wide tracking
	eventKey := fmt.Sprintf("event:riders:%s", location.EventID.String())
	err = client.ZAdd(ctx, eventKey, redis.Z{
		Score:  float64(location.Timestamp.Unix()),
		Member: participantID.String(),
	}).Err()

	return err
}

// GetRiderLocationsFromRedis retrieves locations for all riders in an event
func GetRiderLocationsFromRedis(ctx context.Context, client *redis.Client, eventID uuid.UUID) ([]models.Location, error) {
	eventKey := fmt.Sprintf("event:riders:%s", eventID.String())
	
	// Get all participant IDs in this event
	participantIDs, err := client.ZRange(ctx, eventKey, 0, -1).Result()
	if err != nil {
		return nil, err
	}

	locations := make([]models.Location, 0, len(participantIDs))
	
	for _, pid := range participantIDs {
		key := fmt.Sprintf("location:%s", pid)
		
		result, err := client.HGetAll(ctx, key).Result()
		if err != nil || len(result) == 0 {
			continue // Skip if no location data
		}

		loc := models.Location{
			EventID: eventID,
		}
		
		// Parse UUID
		loc.ParticipantID, _ = uuid.Parse(pid)
		
		// Parse fields
		if lat, ok := result["latitude"]; ok {
			fmt.Sscanf(lat, "%f", &loc.Latitude)
		}
		if lon, ok := result["longitude"]; ok {
			fmt.Sscanf(lon, "%f", &loc.Longitude)
		}
		if speed, ok := result["speed"]; ok {
			fmt.Sscanf(speed, "%f", &loc.Speed)
		}
		if heading, ok := result["heading"]; ok {
			fmt.Sscanf(heading, "%f", &loc.Heading)
		}
		if ts, ok := result["timestamp"]; ok {
			timestamp, _ := strconv.ParseInt(ts, 10, 64)
			loc.Timestamp = time.Unix(timestamp, 0)
		}

		locations = append(locations, loc)
	}

	return locations, nil
}
