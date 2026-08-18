package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ridesync-saas/backend/internal/services"
	"github.com/redis/go-redis/v9"
)

// TrackingHandler handles tracking-related HTTP requests
type TrackingHandler struct {
	trackingService *services.TrackingService
	redisClient     *redis.Client
	hub             *services.Hub
}

// NewTrackingHandler creates a new TrackingHandler
func NewTrackingHandler(trackingService *services.TrackingService, redisClient *redis.Client, hub *services.Hub) *TrackingHandler {
	return &TrackingHandler{
		trackingService: trackingService,
		redisClient:     redisClient,
		hub:             hub,
	}
}

// UpdateLocationHandler handles real-time location updates
func (h *TrackingHandler) UpdateLocationHandler(c *gin.Context) {
	var req struct {
		Latitude  float64 `json:"latitude" binding:"required"`
		Longitude float64 `json:"longitude" binding:"required"`
		Altitude  float64 `json:"altitude,omitempty"`
		Speed     float64 `json:"speed,omitempty"`
		Heading   float64 `json:"heading,omitempty"`
		Accuracy  float64 `json:"accuracy,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get participant ID from context or header
	participantIDStr := c.GetHeader("X-Participant-ID")
	participantID, err := uuid.Parse(participantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid participant ID"})
		return
	}

	// Get event ID from context or header
	eventIDStr := c.GetHeader("X-Event-ID")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	input := services.UpdateLocationInput{
		ParticipantID: participantID,
		EventID:       eventID,
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		Altitude:      req.Altitude,
		Speed:         req.Speed,
		Heading:       req.Heading,
		Accuracy:      req.Accuracy,
	}

	if err := h.trackingService.UpdateLocation(c.Request.Context(), input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update location"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Location updated"})
}

// GetEventRidersHandler handles getting all riders in an event
func (h *TrackingHandler) GetEventRidersHandler(c *gin.Context) {
	eventIDStr := c.Param("eventId")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	// Get locations from last 5 minutes
	locations, err := h.trackingService.GetEventLocations(c.Request.Context(), eventID, time.Now().Add(-5*time.Minute))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rider locations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"riders": locations})
}

// SendSOSHandler handles SOS alert
func (h *TrackingHandler) SendSOSHandler(c *gin.Context) {
	var req struct {
		Message string `json:"message"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get participant ID and event ID
	participantIDStr := c.GetHeader("X-Participant-ID")
	eventIDStr := c.GetHeader("X-Event-ID")

	participantID, _ := uuid.Parse(participantIDStr)
	eventID, _ := uuid.Parse(eventIDStr)

	input := services.SendSOSInput{
		ParticipantID: participantID,
		EventID:       eventID,
		Message:       req.Message,
	}

	alert, err := h.trackingService.SendSOS(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send SOS alert"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "SOS alert sent", "alert_id": alert.ID})
}

// GetEventAlertsHandler handles getting event alerts
func (h *TrackingHandler) GetEventAlertsHandler(c *gin.Context) {
	eventIDStr := c.Param("eventId")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	alerts, err := h.trackingService.GetEventAlerts(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get alerts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"alerts": alerts})
}

// GetChatMessagesHandler handles getting chat messages
func (h *TrackingHandler) GetChatMessagesHandler(c *gin.Context) {
	eventIDStr := c.Param("eventId")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	limit := 50
	offset := 0

	messages, err := h.trackingService.GetChatMessages(c.Request.Context(), eventID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get messages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}

// SendChatMessageHandler handles sending chat messages
func (h *TrackingHandler) SendChatMessageHandler(c *gin.Context) {
	eventIDStr := c.Param("eventId")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	var req struct {
		Message     string `json:"message" binding:"required"`
		MessageType string `json:"message_type,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get sender info from context
	userID, _ := c.Get("userID")
	senderName, _ := c.Get("userName")

	input := services.SendChatMessageInput{
		EventID:     eventID,
		SenderID:    userID.(uuid.UUID),
		SenderName:  senderName.(string),
		Message:     req.Message,
		MessageType: req.MessageType,
	}

	message, err := h.trackingService.SendChatMessage(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send message"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Message sent", "data": message})
}

// ResolveAlertHandler handles resolving an alert
func (h *TrackingHandler) ResolveAlertHandler(c *gin.Context) {
	alertIDStr := c.Param("alertId")
	alertID, err := uuid.Parse(alertIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid alert ID"})
		return
	}

	err = h.trackingService.ResolveAlert(c.Request.Context(), alertID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve alert"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Alert resolved"})
}

// GetRiderProximityHandler handles getting nearby riders
func (h *TrackingHandler) GetRiderProximityHandler(c *gin.Context) {
	participantIDStr := c.Param("participantId")
	participantID, err := uuid.Parse(participantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid participant ID"})
		return
	}

	eventIDStr := c.Query("event_id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	radiusKm := 2.0 // Default 2km radius

	riders, err := h.trackingService.GetRiderProximity(c.Request.Context(), participantID, eventID, radiusKm)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get nearby riders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"nearby_riders": riders, "radius_km": radiusKm})
}
