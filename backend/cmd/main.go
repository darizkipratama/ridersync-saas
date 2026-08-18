package main

import (
	"log"
	"os"

	"github.com/ridesync-saas/backend/internal/config"
	"github.com/ridesync-saas/backend/internal/handlers"
	"github.com/ridesync-saas/backend/internal/middleware"
	"github.com/ridesync-saas/backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize configuration
	cfg := config.LoadConfig()

	// Initialize database connection
	db, err := services.InitDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate models
	if err := services.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to auto-migrate database: %v", err)
	}

	// Initialize Redis connection
	redisClient, err := services.InitRedis(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize WebSocket hub
	hub := services.NewHub()
	go hub.Run()

	// Setup Gin router
	r := gin.Default()

	// CORS middleware
	r.Use(middleware.CORSMiddleware())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "RideSync Backend",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.RegisterHandler(db))
			auth.POST("/login", handlers.LoginHandler(db))
			auth.POST("/refresh", handlers.RefreshTokenHandler(db))
			auth.POST("/logout", middleware.AuthMiddleware(), handlers.LogoutHandler(db))
			auth.POST("/verify-email", handlers.VerifyEmailHandler(db))
			auth.POST("/forgot-password", handlers.ForgotPasswordHandler(db))
			auth.POST("/reset-password", handlers.ResetPasswordHandler(db))
		}

		// User routes (protected)
		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware())
		{
			users.GET("/profile", handlers.GetProfileHandler(db))
			users.PUT("/profile", handlers.UpdateProfileHandler(db))
			users.PUT("/password", handlers.ChangePasswordHandler(db))
		}

		// Event routes
		events := api.Group("/events")
		events.Use(middleware.AuthMiddleware())
		{
			events.POST("/", handlers.CreateEventHandler(db))
			events.GET("/", handlers.ListEventsHandler(db))
			events.GET("/:id", handlers.GetEventHandler(db))
			events.PUT("/:id", handlers.UpdateEventHandler(db))
			events.DELETE("/:id", handlers.DeleteEventHandler(db))
			events.POST("/:id/participants", handlers.AddParticipantHandler(db))
			events.GET("/:id/participants", handlers.ListParticipantsHandler(db))
			events.GET("/:id/checkpoints", handlers.GetCheckpointsHandler(db))
		}

		// Participant routes (protected)
		participants := api.Group("/participants")
		participants.Use(middleware.AuthMiddleware())
		{
			participants.GET("/my-events", handlers.GetMyEventsHandler(db))
			participants.POST("/join", handlers.JoinEventHandler(db))
		}

		// Real-time tracking routes
		tracking := api.Group("/tracking")
		tracking.Use(middleware.AuthMiddleware())
		{
			tracking.POST("/location", handlers.UpdateLocationHandler(db, redisClient, hub))
			tracking.GET("/event/:eventId/riders", handlers.GetEventRidersHandler(db, redisClient))
		}

		// SOS/Alert routes
		alerts := api.Group("/alerts")
		alerts.Use(middleware.AuthMiddleware())
		{
			alerts.POST("/sos", handlers.SendSOSHandler(db, redisClient, hub))
			alerts.GET("/event/:eventId", handlers.GetEventAlertsHandler(db))
		}

		// Chat routes
		chats := api.Group("/chats")
		chats.Use(middleware.AuthMiddleware())
		{
			chats.GET("/event/:eventId", handlers.GetChatMessagesHandler(db))
			chats.POST("/event/:eventId", handlers.SendChatMessageHandler(db, redisClient, hub))
		}

		// Payment/Subscription routes
		payments := api.Group("/payments")
		payments.Use(middleware.AuthMiddleware())
		{
			payments.GET("/subscription", handlers.GetSubscriptionHandler(db))
			payments.POST("/subscription", handlers.CreateSubscriptionHandler(db))
			payments.POST("/webhook/stripe", handlers.StripeWebhookHandler(db))
		}
	}

	// WebSocket endpoint for real-time updates
	r.GET("/ws", handlers.WebSocketHandler(hub))

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting RideSync server on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
