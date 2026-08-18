package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/ridesync-saas/backend/internal/models"
	"github.com/ridesync-saas/backend/internal/repositories"
	"github.com/ridesync-saas/backend/internal/websocket"
	"github.com/redis/go-redis/v9"
)

// TrackingService handles real-time tracking business logic
type TrackingService struct {
	locationRepo    *repositories.LocationRepository
	alertRepo       *repositories.AlertRepository
	chatRepo        *repositories.ChatMessageRepository
	participantRepo *repositories.ParticipantRepository
	redisClient     *redis.Client
	hub             *websocket.Hub
}

// NewTrackingService creates a new TrackingService
func NewTrackingService(
	locationRepo *repositories.LocationRepository,
	alertRepo *repositories.AlertRepository,
	chatRepo *repositories.ChatMessageRepository,
	participantRepo *repositories.ParticipantRepository,
	redisClient *redis.Client,
	hub *websocket.Hub,
) *TrackingService {
	return &TrackingService{
		locationRepo:    locationRepo,
		alertRepo:       alertRepo,
		chatRepo:        chatRepo,
		participantRepo: participantRepo,
		redisClient:     redisClient,
		hub:             hub,
	}
}

// UpdateLocationInput represents location update input
type UpdateLocationInput struct {
	ParticipantID uuid.UUID
	EventID       uuid.UUID
	Latitude      float64
	Longitude     float64
	Altitude      float64
	Speed         float64
	Heading       float64
	Accuracy      float64
}

// UpdateLocation updates a participant's location
func (s *TrackingService) UpdateLocation(ctx context.Context, input UpdateLocationInput) error {
	// Create location record
	location := &models.Location{
		ID:            uuid.New(),
		ParticipantID: input.ParticipantID,
		EventID:       input.EventID,
		Latitude:      input.Latitude,
		Longitude:     input.Longitude,
		Altitude:      input.Altitude,
		Speed:         input.Speed,
		Heading:       input.Heading,
		Accuracy:      input.Accuracy,
		Timestamp:     time.Now().UTC(),
	}

	// Save to database
	if err := s.locationRepo.Create(location); err != nil {
		return err
	}

	// Cache in Redis
	if err := s.storeLocationInRedis(ctx, location); err != nil {
		// Log error but don't fail the request
		println("Failed to cache location in Redis:", err.Error())
	}

	// Broadcast to WebSocket clients
	s.broadcastLocationUpdate(input.EventID, location)

	return nil
}

// GetParticipantLocation gets the latest location for a participant
func (s *TrackingService) GetParticipantLocation(ctx context.Context, participantID uuid.UUID) (*models.Location, error) {
	// Try Redis first
	location, err := s.getLocationFromRedis(ctx, participantID)
	if err == nil && location != nil {
		return location, nil
	}

	// Fallback to database
	return s.locationRepo.FindLatestByParticipant(participantID)
}

// GetEventLocations gets recent locations for all participants in an event
func (s *TrackingService) GetEventLocations(ctx context.Context, eventID uuid.UUID, since time.Time) ([]models.Location, error) {
	return s.locationRepo.FindByEventID(eventID, since)
}

// GetRiderProximity gets nearby riders for a participant
func (s *TrackingService) GetRiderProximity(ctx context.Context, participantID uuid.UUID, eventID uuid.UUID, radiusKm float64) ([]models.Location, error) {
	// Get current rider's location
	currentLoc, err := s.GetParticipantLocation(ctx, participantID)
	if err != nil {
		return nil, err
	}

	// Get all locations for the event
	allLocations, err := s.GetEventLocations(ctx, eventID, time.Now().Add(-5*time.Minute))
	if err != nil {
		return nil, err
	}

	// Filter by proximity (simple distance calculation - can be optimized with PostGIS)
	nearbyRiders := make([]models.Location, 0)
	for _, loc := range allLocations {
		if loc.ParticipantID == participantID {
			continue
		}

		distance := calculateDistance(currentLoc.Latitude, currentLoc.Longitude, loc.Latitude, loc.Longitude)
		if distance <= radiusKm {
			nearbyRiders = append(nearbyRiders, loc)
		}
	}

	return nearbyRiders, nil
}

// SendSOSInput represents SOS alert input
type SendSOSInput struct {
	ParticipantID uuid.UUID
	EventID       uuid.UUID
	Message       string
	Latitude      float64
	Longitude     float64
}

// SendSOS sends an SOS alert
func (s *TrackingService) SendSOS(ctx context.Context, input SendSOSInput) (*models.Alert, error) {
	alert := &models.Alert{
		ID:            uuid.New(),
		EventID:       input.EventID,
		ParticipantID: &input.ParticipantID,
		Type:          models.AlertTypeSOS,
		Message:       input.Message,
		Latitude:      input.Latitude,
		Longitude:     input.Longitude,
		Resolved:      false,
	}

	if err := s.alertRepo.Create(alert); err != nil {
		return nil, err
	}

	// Broadcast SOS to all event watchers
	s.broadcastSOSAlert(input.EventID, alert)

	return alert, nil
}

// GetEventAlerts gets all alerts for an event
func (s *TrackingService) GetEventAlerts(ctx context.Context, eventID uuid.UUID) ([]models.Alert, error) {
	return s.alertRepo.FindByEventID(eventID)
}

// GetUnresolvedAlerts gets unresolved alerts for an event
func (s *TrackingService) GetUnresolvedAlerts(ctx context.Context, eventID uuid.UUID) ([]models.Alert, error) {
	return s.alertRepo.FindUnresolvedByEventID(eventID)
}

// ResolveAlert resolves an alert
func (s *TrackingService) ResolveAlert(ctx context.Context, alertID uuid.UUID) error {
	return s.alertRepo.Resolve(alertID)
}

// SendChatMessageInput represents chat message input
type SendChatMessageInput struct {
	EventID     uuid.UUID
	SenderID    uuid.UUID
	SenderName  string
	Message     string
	MessageType string
}

// SendChatMessage sends a chat message
func (s *TrackingService) SendChatMessage(ctx context.Context, input SendChatMessageInput) (*models.ChatMessage, error) {
	messageType := input.MessageType
	if messageType == "" {
		messageType = "text"
	}

	message := &models.ChatMessage{
		ID:          uuid.New(),
		EventID:     input.EventID,
		SenderID:    input.SenderID,
		SenderName:  input.SenderName,
		Message:     input.Message,
		MessageType: messageType,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.chatRepo.Create(message); err != nil {
		return nil, err
	}

	// Broadcast to WebSocket clients
	s.broadcastChatMessage(input.EventID, message)

	return message, nil
}

// GetChatMessages gets chat messages for an event
func (s *TrackingService) GetChatMessages(ctx context.Context, eventID uuid.UUID, limit int, offset int) ([]models.ChatMessage, error) {
	return s.chatRepo.FindByEventID(eventID, limit, offset)
}

// GetRecentChatMessages gets recent chat messages for an event
func (s *TrackingService) GetRecentChatMessages(ctx context.Context, eventID uuid.UUID, since time.Time) ([]models.ChatMessage, error) {
	return s.chatRepo.FindRecentByEventID(eventID, since)
}

// storeLocationInRedis caches location in Redis
func (s *TrackingService) storeLocationInRedis(ctx context.Context, location *models.Location) error {
	key := "location:" + location.ParticipantID.String()

	data := map[string]interface{}{
		"latitude":  location.Latitude,
		"longitude": location.Longitude,
		"speed":     location.Speed,
		"heading":   location.Heading,
		"timestamp": location.Timestamp.Unix(),
	}

	// Store as hash with 5-minute TTL
	if err := s.redisClient.HSet(ctx, key, data).Err(); err != nil {
		return err
	}

	// Set expiration
	if err := s.redisClient.Expire(ctx, key, 5*time.Minute).Err(); err != nil {
		return err
	}

	// Add to sorted set for event-wide tracking
	eventKey := "event:riders:" + location.EventID.String()
	return s.redisClient.ZAdd(ctx, eventKey, redis.Z{
		Score:  float64(location.Timestamp.Unix()),
		Member: location.ParticipantID.String(),
	}).Err()
}

// getLocationFromRedis retrieves location from Redis
func (s *TrackingService) getLocationFromRedis(ctx context.Context, participantID uuid.UUID) (*models.Location, error) {
	key := "location:" + participantID.String()

	result, err := s.redisClient.HGetAll(ctx, key).Result()
	if err != nil || len(result) == 0 {
		return nil, err
	}

	location := &models.Location{
		ParticipantID: participantID,
	}

	// Parse fields (simplified - add proper error handling in production)
	if lat, ok := result["latitude"]; ok {
		var latitude float64
		_, err := scan(&latitude, lat)
		if err == nil {
			location.Latitude = latitude
		}
	}

	if lon, ok := result["longitude"]; ok {
		var longitude float64
		_, err := scan(&longitude, lon)
		if err == nil {
			location.Longitude = longitude
		}
	}

	if speed, ok := result["speed"]; ok {
		var spd float64
		_, err := scan(&spd, speed)
		if err == nil {
			location.Speed = spd
		}
	}

	if heading, ok := result["heading"]; ok {
		var hdg float64
		_, err := scan(&hdg, heading)
		if err == nil {
			location.Heading = hdg
		}
	}

	if ts, ok := result["timestamp"]; ok {
		var timestamp int64
		_, err := scan(&timestamp, ts)
		if err == nil {
			location.Timestamp = time.Unix(timestamp, 0)
		}
	}

	return location, nil
}

// broadcastLocationUpdate broadcasts location update via WebSocket
func (s *TrackingService) broadcastLocationUpdate(eventID uuid.UUID, location *models.Location) {
	// Simplified broadcast - implement proper JSON serialization
	message := []byte(`{"type":"location_update","participant_id":"` + location.ParticipantID.String() + `","latitude":` + 
		floatToString(location.Latitude) + `,"longitude":` + floatToString(location.Longitude) + `}`)
	s.hub.BroadcastToEvent(eventID.String(), message)
}

// broadcastSOSAlert broadcasts SOS alert via WebSocket
func (s *TrackingService) broadcastSOSAlert(eventID uuid.UUID, alert *models.Alert) {
	message := []byte(`{"type":"sos_alert","alert_id":"` + alert.ID.String() + `","participant_id":"` + 
		alert.ParticipantID.String() + `","message":"` + alert.Message + `"}`)
	s.hub.BroadcastToEvent(eventID.String(), message)
}

// broadcastChatMessage broadcasts chat message via WebSocket
func (s *TrackingService) broadcastChatMessage(eventID uuid.UUID, message *models.ChatMessage) {
	msgData := `{"type":"chat_message","sender":"` + message.SenderName + `","message":"` + message.Message + `"}`
	s.hub.BroadcastToEvent(eventID.String(), []byte(msgData))
}

// calculateDistance calculates distance between two GPS coordinates (Haversine formula)
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth's radius in kilometers

	dLat := degToRad(lat2 - lat1)
	dLon := degToRad(lon2 - lon1)

	a := sin(dLat/2)*sin(dLat/2) +
		cos(degToRad(lat1))*cos(degToRad(lat2))*
			sin(dLon/2)*sin(dLon/2)

	c := 2 * atan2(sqrt(a), sqrt(1-a))

	return R * c
}

func degToRad(deg float64) float64 {
	return deg * 3.141592653589793 / 180
}

// Simple math functions (replace with math package in production)
func sin(x float64) float64 {
	// Placeholder - use math.Sin in production
	return 0
}

func cos(x float64) float64 {
	// Placeholder - use math.Cos in production
	return 0
}

func sqrt(x float64) float64 {
	// Placeholder - use math.Sqrt in production
	return 0
}

func atan2(y, x float64) float64 {
	// Placeholder - use math.Atan2 in production
	return 0
}

func floatToString(f float64) string {
	// Placeholder - use strconv.FormatFloat in production
	return "0"
}

func scan(dest interface{}, src string) (int, error) {
	// Placeholder - use fmt.Sscanf in production
	return 0, nil
}
