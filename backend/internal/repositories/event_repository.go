package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/ridesync-saas/backend/internal/models"
	"gorm.io/gorm"
)

// EventRepository handles database operations for Event model
type EventRepository struct {
	db *gorm.DB
}

// NewEventRepository creates a new EventRepository
func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

// Create creates a new event
func (r *EventRepository) Create(event *models.Event) error {
	return r.db.Create(event).Error
}

// FindByID finds an event by ID with organizer and checkpoints preloaded
func (r *EventRepository) FindByID(id uuid.UUID) (*models.Event, error) {
	var event models.Event
	err := r.db.Preload("Checkpoints").First(&event, id).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// FindByOrganizerID finds all events for an organizer
func (r *EventRepository) FindByOrganizerID(organizerID uuid.UUID) ([]models.Event, error) {
	var events []models.Event
	err := r.db.Where("organizer_id = ?", organizerID).Order("created_at DESC").Find(&events).Error
	return events, err
}

// FindByAccessCode finds an event by access code
func (r *EventRepository) FindByAccessCode(accessCode string) (*models.Event, error) {
	var event models.Event
	err := r.db.Where("access_code = ?", accessCode).First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// Update updates an event
func (r *EventRepository) Update(event *models.Event) error {
	return r.db.Save(event).Error
}

// Delete soft deletes an event
func (r *EventRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Event{}, id).Error
}

// UpdateStatus updates event status
func (r *EventRepository) UpdateStatus(id uuid.UUID, status string) error {
	return r.db.Model(&models.Event{}).Where("id = ?", id).Update("status", status).Error
}

// FindActiveEvents finds all active events
func (r *EventRepository) FindActiveEvents() ([]models.Event, error) {
	var events []models.Event
	err := r.db.Where("status = ?", models.EventStatusActive).Find(&events).Error
	return events, err
}

// CountEventsForOrganizer counts events for an organizer in a time period
func (r *EventRepository) CountEventsForOrganizer(organizerID uuid.UUID, startDate time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&models.Event{}).Where("organizer_id = ? AND created_at >= ?", organizerID, startDate).Count(&count).Error
	return count, err
}

// CheckpointRepository handles database operations for Checkpoint model
type CheckpointRepository struct {
	db *gorm.DB
}

// NewCheckpointRepository creates a new CheckpointRepository
func NewCheckpointRepository(db *gorm.DB) *CheckpointRepository {
	return &CheckpointRepository{db: db}
}

// Create creates a new checkpoint
func (r *CheckpointRepository) Create(checkpoint *models.Checkpoint) error {
	return r.db.Create(checkpoint).Error
}

// CreateBatch creates multiple checkpoints
func (r *CheckpointRepository) CreateBatch(checkpoints []*models.Checkpoint) error {
	return r.db.CreateInBatches(checkpoints, len(checkpoints)).Error
}

// FindByEventID finds all checkpoints for an event ordered by order
func (r *CheckpointRepository) FindByEventID(eventID uuid.UUID) ([]models.Checkpoint, error) {
	var checkpoints []models.Checkpoint
	err := r.db.Where("event_id = ?", eventID).Order("\"order\" ASC").Find(&checkpoints).Error
	return checkpoints, err
}

// DeleteByEventID deletes all checkpoints for an event
func (r *CheckpointRepository) DeleteByEventID(eventID uuid.UUID) error {
	return r.db.Where("event_id = ?", eventID).Delete(&models.Checkpoint{}).Error
}

// ParticipantRepository handles database operations for Participant model
type ParticipantRepository struct {
	db *gorm.DB
}

// NewParticipantRepository creates a new ParticipantRepository
func NewParticipantRepository(db *gorm.DB) *ParticipantRepository {
	return &ParticipantRepository{db: db}
}

// Create creates a new participant
func (r *ParticipantRepository) Create(participant *models.Participant) error {
	return r.db.Create(participant).Error
}

// FindByID finds a participant by ID
func (r *ParticipantRepository) FindByID(id uuid.UUID) (*models.Participant, error) {
	var participant models.Participant
	err := r.db.First(&participant, id).Error
	if err != nil {
		return nil, err
	}
	return &participant, nil
}

// FindByEventID finds all participants for an event
func (r *ParticipantRepository) FindByEventID(eventID uuid.UUID) ([]models.Participant, error) {
	var participants []models.Participant
	err := r.db.Where("event_id = ?", eventID).Find(&participants).Error
	return participants, err
}

// FindByUserID finds participants by user ID
func (r *ParticipantRepository) FindByUserID(userID uuid.UUID) ([]models.Participant, error) {
	var participants []models.Participant
	err := r.db.Where("user_id = ?", userID).Find(&participants).Error
	return participants, err
}

// FindByQRCode finds a participant by QR code
func (r *ParticipantRepository) FindByQRCode(qrCode string) (*models.Participant, error) {
	var participant models.Participant
	err := r.db.Where("qr_code = ?", qrCode).First(&participant).Error
	if err != nil {
		return nil, err
	}
	return &participant, nil
}

// Update updates a participant
func (r *ParticipantRepository) Update(participant *models.Participant) error {
	return r.db.Save(participant).Error
}

// Delete deletes a participant
func (r *ParticipantRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Participant{}, id).Error
}

// CountByEventID counts participants in an event
func (r *ParticipantRepository) CountByEventID(eventID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&models.Participant{}).Where("event_id = ?", eventID).Count(&count).Error
	return count, err
}

// UpdateWaiverSigned marks waiver as signed
func (r *ParticipantRepository) UpdateWaiverSigned(id uuid.UUID) error {
	return r.db.Model(&models.Participant{}).Where("id = ?", id).Update("waiver_signed", true).Error
}
