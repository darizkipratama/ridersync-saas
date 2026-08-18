package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ridesync-saas/backend/internal/services"
)

// EventHandler handles event-related HTTP requests
type EventHandler struct {
	eventService *services.EventService
}

// NewEventHandler creates a new EventHandler
func NewEventHandler(eventService *services.EventService) *EventHandler {
	return &EventHandler{eventService: eventService}
}

// CreateEventHandler handles event creation
func (h *EventHandler) CreateEventHandler(c *gin.Context) {
	organizerID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req struct {
		Name            string                      `json:"name" binding:"required"`
		Description     string                      `json:"description"`
		StartDate       string                      `json:"start_date" binding:"required"`
		EndDate         string                      `json:"end_date" binding:"required"`
		MaxParticipants int                         `json:"max_participants"`
		MaxSpeedLimit   int                         `json:"max_speed_limit"`
		Checkpoints     []services.CheckpointInput  `json:"checkpoints"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse dates (simplified - use proper date parsing in production)
	input := services.CreateEventInput{
		OrganizerID:     organizerID.(uuid.UUID),
		Name:            req.Name,
		Description:     req.Description,
		MaxParticipants: req.MaxParticipants,
		MaxSpeedLimit:   req.MaxSpeedLimit,
		Checkpoints:     req.Checkpoints,
	}

	event, err := h.eventService.CreateEvent(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, event)
}

// GetEventHandler handles getting a single event
func (h *EventHandler) GetEventHandler(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	event, err := h.eventService.GetEvent(c.Request.Context(), eventID)
	if err != nil {
		if err == services.ErrEventNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, event)
}

// ListEventsHandler handles listing events
func (h *EventHandler) ListEventsHandler(c *gin.Context) {
	organizerID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	events, err := h.eventService.ListEvents(c.Request.Context(), organizerID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"events": events})
}

// UpdateEventHandler handles updating an event
func (h *EventHandler) UpdateEventHandler(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	var req struct {
		Name            string    `json:"name"`
		Description     string    `json:"description"`
		StartDate       string    `json:"start_date"`
		EndDate         string    `json:"end_date"`
		MaxParticipants int       `json:"max_participants"`
		MaxSpeedLimit   int       `json:"max_speed_limit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := services.UpdateEventInput{
		Name:            req.Name,
		Description:     req.Description,
		MaxParticipants: req.MaxParticipants,
		MaxSpeedLimit:   req.MaxSpeedLimit,
	}

	event, err := h.eventService.UpdateEvent(c.Request.Context(), eventID, input)
	if err != nil {
		if err == services.ErrEventNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, event)
}

// DeleteEventHandler handles deleting an event
func (h *EventHandler) DeleteEventHandler(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	err = h.eventService.DeleteEvent(c.Request.Context(), eventID)
	if err != nil {
		if err == services.ErrEventNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Event deleted successfully"})
}

// GetCheckpointsHandler handles getting event checkpoints
func (h *EventHandler) GetCheckpointsHandler(c *gin.Context) {
	eventIDStr := c.Param("eventId")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	checkpoints, err := h.eventService.GetCheckpoints(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"checkpoints": checkpoints})
}

// AddParticipantHandler handles adding a participant to an event
func (h *EventHandler) AddParticipantHandler(c *gin.Context) {
	eventIDStr := c.Param("eventId")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	var req struct {
		BibNumber        string     `json:"bib_number"`
		FirstName        string     `json:"first_name" binding:"required"`
		LastName         string     `json:"last_name" binding:"required"`
		Email            string     `json:"email"`
		Phone            string     `json:"phone" binding:"required"`
		EmergencyContact string     `json:"emergency_contact" binding:"required"`
		EmergencyPhone   string     `json:"emergency_phone" binding:"required"`
		BikeType         string     `json:"bike_type"`
		BikeModel        string     `json:"bike_model"`
		UserID           *uuid.UUID `json:"user_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := services.AddParticipantInput{
		EventID:          eventID,
		UserID:           req.UserID,
		BibNumber:        req.BibNumber,
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		Email:            req.Email,
		Phone:            req.Phone,
		EmergencyContact: req.EmergencyContact,
		EmergencyPhone:   req.EmergencyPhone,
		BikeType:         req.BikeType,
		BikeModel:        req.BikeModel,
	}

	participant, err := h.eventService.AddParticipant(c.Request.Context(), input)
	if err != nil {
		if err == services.ErrEventNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
			return
		}
		if err == services.ErrEventFull {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Event is full"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, participant)
}

// ListParticipantsHandler handles listing participants
func (h *EventHandler) ListParticipantsHandler(c *gin.Context) {
	eventIDStr := c.Param("eventId")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	participants, err := h.eventService.ListParticipants(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"participants": participants})
}

// JoinEventHandler handles joining an event with access code
func (h *EventHandler) JoinEventHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req struct {
		AccessCode string `json:"access_code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	participant, err := h.eventService.JoinEventWithCode(c.Request.Context(), userID.(uuid.UUID), req.AccessCode)
	if err != nil {
		if err == services.ErrInvalidAccessCode {
			c.JSON(http.StatusNotFound, gin.H{"error": "Invalid access code"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Joined event successfully",
		"participant": participant,
	})
}

// GetMyEventsHandler handles getting user's events
func (h *EventHandler) GetMyEventsHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// This would need a service method to get events by participant
	// For now, return empty list
	c.JSON(http.StatusOK, gin.H{"events": []interface{}{}})
}
