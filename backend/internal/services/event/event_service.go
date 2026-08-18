package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/ridesync-saas/backend/internal/models"
	"github.com/ridesync-saas/backend/internal/repositories"
)

// EventService handles event-related business logic
type EventService struct {
	eventRepo       *repositories.EventRepository
	checkpointRepo  *repositories.CheckpointRepository
	participantRepo *repositories.ParticipantRepository
	subscriptionRepo *repositories.SubscriptionRepository
}

// NewEventService creates a new EventService
func NewEventService(
	eventRepo *repositories.EventRepository,
	checkpointRepo *repositories.CheckpointRepository,
	participantRepo *repositories.ParticipantRepository,
	subscriptionRepo *repositories.SubscriptionRepository,
) *EventService {
	return &EventService{
		eventRepo:       eventRepo,
		checkpointRepo:  checkpointRepo,
		participantRepo: participantRepo,
		subscriptionRepo: subscriptionRepo,
	}
}

// CreateEventInput represents input for creating an event
type CreateEventInput struct {
	OrganizerID     uuid.UUID
	Name            string
	Description     string
	StartDate       time.Time
	EndDate         time.Time
	MaxParticipants int
	MaxSpeedLimit   int
	RouteGeoJSON    []byte
	Checkpoints     []CheckpointInput
}

// CheckpointInput represents checkpoint data for event creation
type CheckpointInput struct {
	Name      string
	Type      string
	Latitude  float64
	Longitude float64
	Order     int
}

// CreateEvent creates a new event
func (s *EventService) CreateEvent(ctx context.Context, input CreateEventInput) (*models.Event, error) {
	// Check subscription limits
	if err := s.checkEventLimit(input.OrganizerID); err != nil {
		return nil, err
	}

	// Generate unique access code
	accessCode := s.generateAccessCode()

	// Create event
	event := &models.Event{
		ID:              uuid.New(),
		OrganizerID:     input.OrganizerID,
		Name:            input.Name,
		Description:     input.Description,
		StartDate:       input.StartDate,
		EndDate:         input.EndDate,
		Status:          models.EventStatusDraft,
		AccessCode:      accessCode,
		MaxParticipants: input.MaxParticipants,
		MaxSpeedLimit:   input.MaxSpeedLimit,
		RouteGeoJSON:    input.RouteGeoJSON,
	}

	if err := s.eventRepo.Create(event); err != nil {
		return nil, err
	}

	// Create checkpoints if provided
	if len(input.Checkpoints) > 0 {
		checkpoints := make([]*models.Checkpoint, len(input.Checkpoints))
		for i, cp := range input.Checkpoints {
			checkpoints[i] = &models.Checkpoint{
				ID:        uuid.New(),
				EventID:   event.ID,
				Name:      cp.Name,
				Type:      cp.Type,
				Latitude:  cp.Latitude,
				Longitude: cp.Longitude,
				Order:     cp.Order,
			}
		}
		if err := s.checkpointRepo.CreateBatch(checkpoints); err != nil {
			// Rollback event creation
			s.eventRepo.Delete(event.ID)
			return nil, err
		}
	}

	return event, nil
}

// UpdateEventInput represents input for updating an event
type UpdateEventInput struct {
	Name            string
	Description     string
	StartDate       time.Time
	EndDate         time.Time
	MaxParticipants int
	MaxSpeedLimit   int
	RouteGeoJSON    []byte
}

// UpdateEvent updates an existing event
func (s *EventService) UpdateEvent(ctx context.Context, eventID uuid.UUID, input UpdateEventInput) (*models.Event, error) {
	event, err := s.eventRepo.FindByID(eventID)
	if err != nil {
		return nil, ErrEventNotFound
	}

	// Update fields
	event.Name = input.Name
	event.Description = input.Description
	event.StartDate = input.StartDate
	event.EndDate = input.EndDate
	event.MaxParticipants = input.MaxParticipants
	event.MaxSpeedLimit = input.MaxSpeedLimit
	event.RouteGeoJSON = input.RouteGeoJSON

	if err := s.eventRepo.Update(event); err != nil {
		return nil, err
	}

	return event, nil
}

// GetEvent gets an event by ID
func (s *EventService) GetEvent(ctx context.Context, eventID uuid.UUID) (*models.Event, error) {
	event, err := s.eventRepo.FindByID(eventID)
	if err != nil {
		return nil, ErrEventNotFound
	}
	return event, nil
}

// GetEventByAccessCode gets an event by access code
func (s *EventService) GetEventByAccessCode(ctx context.Context, accessCode string) (*models.Event, error) {
	event, err := s.eventRepo.FindByAccessCode(accessCode)
	if err != nil {
		return nil, ErrInvalidAccessCode
	}
	return event, nil
}

// ListEvents lists events for an organizer
func (s *EventService) ListEvents(ctx context.Context, organizerID uuid.UUID) ([]models.Event, error) {
	return s.eventRepo.FindByOrganizerID(organizerID)
}

// DeleteEvent deletes an event
func (s *EventService) DeleteEvent(ctx context.Context, eventID uuid.UUID) error {
	_, err := s.eventRepo.FindByID(eventID)
	if err != nil {
		return ErrEventNotFound
	}

	// Delete checkpoints first
	if err := s.checkpointRepo.DeleteByEventID(eventID); err != nil {
		return err
	}

	return s.eventRepo.Delete(eventID)
}

// UpdateEventStatus updates event status
func (s *EventService) UpdateEventStatus(ctx context.Context, eventID uuid.UUID, status string) error {
	validStatuses := map[string]bool{
		models.EventStatusDraft:     true,
		models.EventStatusActive:    true,
		models.EventStatusCompleted: true,
		models.EventStatusCancelled: true,
	}

	if !validStatuses[status] {
		return errors.New("invalid status")
	}

	return s.eventRepo.UpdateStatus(eventID, status)
}

// AddCheckpoint adds a checkpoint to an event
func (s *EventService) AddCheckpoint(ctx context.Context, eventID uuid.UUID, name, checkpointType string, latitude, longitude float64, order int) (*models.Checkpoint, error) {
	_, err := s.eventRepo.FindByID(eventID)
	if err != nil {
		return nil, ErrEventNotFound
	}

	checkpoint := &models.Checkpoint{
		ID:        uuid.New(),
		EventID:   eventID,
		Name:      name,
		Type:      checkpointType,
		Latitude:  latitude,
		Longitude: longitude,
		Order:     order,
	}

	if err := s.checkpointRepo.Create(checkpoint); err != nil {
		return nil, err
	}

	return checkpoint, nil
}

// GetCheckpoints gets all checkpoints for an event
func (s *EventService) GetCheckpoints(ctx context.Context, eventID uuid.UUID) ([]models.Checkpoint, error) {
	return s.checkpointRepo.FindByEventID(eventID)
}

// AddParticipantInput represents input for adding a participant
type AddParticipantInput struct {
	EventID          uuid.UUID
	UserID           *uuid.UUID
	BibNumber        string
	FirstName        string
	LastName         string
	Email            string
	Phone            string
	EmergencyContact string
	EmergencyPhone   string
	BikeType         string
	BikeModel        string
}

// AddParticipant adds a participant to an event
func (s *EventService) AddParticipant(ctx context.Context, input AddParticipantInput) (*models.Participant, error) {
	// Check event exists and is not full
	event, err := s.eventRepo.FindByID(input.EventID)
	if err != nil {
		return nil, ErrEventNotFound
	}

	// Check participant limit
	count, err := s.participantRepo.CountByEventID(input.EventID)
	if err != nil {
		return nil, err
	}

	if event.MaxParticipants > 0 && int(count) >= event.MaxParticipants {
		return nil, ErrEventFull
	}

	// Generate QR code
	qrCode := s.generateQRCode()

	participant := &models.Participant{
		ID:               uuid.New(),
		EventID:          input.EventID,
		UserID:           input.UserID,
		BibNumber:        input.BibNumber,
		FirstName:        input.FirstName,
		LastName:         input.LastName,
		Email:            input.Email,
		Phone:            input.Phone,
		EmergencyContact: input.EmergencyContact,
		EmergencyPhone:   input.EmergencyPhone,
		BikeType:         input.BikeType,
		BikeModel:        input.BikeModel,
		QRCode:           qrCode,
		JoinedAt:         time.Now(),
	}

	if err := s.participantRepo.Create(participant); err != nil {
		return nil, err
	}

	return participant, nil
}

// GetParticipant gets a participant by ID
func (s *EventService) GetParticipant(ctx context.Context, participantID uuid.UUID) (*models.Participant, error) {
	participant, err := s.participantRepo.FindByID(participantID)
	if err != nil {
		return nil, ErrParticipantNotFound
	}
	return participant, nil
}

// ListParticipants lists all participants in an event
func (s *EventService) ListParticipants(ctx context.Context, eventID uuid.UUID) ([]models.Participant, error) {
	return s.participantRepo.FindByEventID(eventID)
}

// RemoveParticipant removes a participant from an event
func (s *EventService) RemoveParticipant(ctx context.Context, participantID uuid.UUID) error {
	_, err := s.participantRepo.FindByID(participantID)
	if err != nil {
		return ErrParticipantNotFound
	}
	return s.participantRepo.Delete(participantID)
}

// JoinEventWithCode allows a rider to join an event using access code
func (s *EventService) JoinEventWithCode(ctx context.Context, userID uuid.UUID, accessCode string) (*models.Participant, error) {
	// Find event by access code
	event, err := s.eventRepo.FindByAccessCode(accessCode)
	if err != nil {
		return nil, ErrInvalidAccessCode
	}

	// Check if already joined
	existingParticipants, _ := s.participantRepo.FindByUserID(userID)
	for _, p := range existingParticipants {
		if p.EventID == event.ID {
			return nil, errors.New("already joined this event")
		}
	}

	// Create participant record (basic info - user can update later)
	qrCode := s.generateQRCode()
	participant := &models.Participant{
		ID:        uuid.New(),
		EventID:   event.ID,
		UserID:    &userID,
		BibNumber: s.generateBibNumber(),
		QRCode:    qrCode,
		JoinedAt:  time.Now(),
	}

	if err := s.participantRepo.Create(participant); err != nil {
		return nil, err
	}

	return participant, nil
}

// checkEventLimit checks if organizer has reached event limit
func (s *EventService) checkEventLimit(organizerID uuid.UUID) error {
	// Find organizer's subscription
	sub, err := s.subscriptionRepo.FindByOrganizerID(organizerID)
	if err != nil {
		// No subscription found - allow limited access or return error
		return errors.New("no active subscription found")
	}

	if sub.Status != "active" {
		return errors.New("subscription is not active")
	}

	// Count events this month
	startOfMonth := time.Now().Truncate(time.Hour * 24)
	startOfMonth = startOfMonth.AddDate(0, 0, -startOfMonth.Day()+1)

	count, err := s.eventRepo.CountEventsForOrganizer(organizerID, startOfMonth)
	if err != nil {
		return err
	}

	if count >= int64(sub.MaxEventsPerMonth) {
		return errors.New("monthly event limit reached")
	}

	return nil
}

// generateAccessCode generates a unique access code
func (s *EventService) generateAccessCode() string {
	// Simple implementation - use UUID prefix
	return uuid.New().String()[:8]
}

// generateQRCode generates a unique QR code
func (s *EventService) generateQRCode() string {
	return uuid.New().String()
}

// generateBibNumber generates a bib number
func (s *EventService) generateBibNumber() string {
	return uuid.New().String()[:6]
}
