package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/ridesync-saas/backend/internal/models"
	"gorm.io/gorm"
)

// LocationRepository handles database operations for Location model
type LocationRepository struct {
	db *gorm.DB
}

// NewLocationRepository creates a new LocationRepository
func NewLocationRepository(db *gorm.DB) *LocationRepository {
	return &LocationRepository{db: db}
}

// Create creates a new location record
func (r *LocationRepository) Create(location *models.Location) error {
	return r.db.Create(location).Error
}

// CreateBatch creates multiple location records
func (r *LocationRepository) CreateBatch(locations []*models.Location) error {
	return r.db.CreateInBatches(locations, len(locations)).Error
}

// FindByParticipantID finds recent locations for a participant
func (r *LocationRepository) FindByParticipantID(participantID uuid.UUID, limit int) ([]models.Location, error) {
	var locations []models.Location
	err := r.db.Where("participant_id = ?", participantID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&locations).Error
	return locations, err
}

// FindByEventID finds recent locations for all participants in an event
func (r *LocationRepository) FindByEventID(eventID uuid.UUID, since time.Time) ([]models.Location, error) {
	var locations []models.Location
	err := r.db.Where("event_id = ? AND timestamp >= ?", eventID, since).
		Order("timestamp DESC").
		Find(&locations).Error
	return locations, err
}

// FindLatestByParticipant finds the latest location for a participant
func (r *LocationRepository) FindLatestByParticipant(participantID uuid.UUID) (*models.Location, error) {
	var location models.Location
	err := r.db.Where("participant_id = ?", participantID).
		Order("timestamp DESC").
		First(&location).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// DeleteOld deletes locations older than specified time
func (r *LocationRepository) DeleteOld(before time.Time) error {
	return r.db.Where("timestamp < ?", before).Delete(&models.Location{}).Error
}

// AlertRepository handles database operations for Alert model
type AlertRepository struct {
	db *gorm.DB
}

// NewAlertRepository creates a new AlertRepository
func NewAlertRepository(db *gorm.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

// Create creates a new alert
func (r *AlertRepository) Create(alert *models.Alert) error {
	return r.db.Create(alert).Error
}

// FindByID finds an alert by ID
func (r *AlertRepository) FindByID(id uuid.UUID) (*models.Alert, error) {
	var alert models.Alert
	err := r.db.First(&alert, id).Error
	if err != nil {
		return nil, err
	}
	return &alert, nil
}

// FindByEventID finds all alerts for an event
func (r *AlertRepository) FindByEventID(eventID uuid.UUID) ([]models.Alert, error) {
	var alerts []models.Alert
	err := r.db.Where("event_id = ?", eventID).Order("created_at DESC").Find(&alerts).Error
	return alerts, err
}

// FindUnresolvedByEventID finds unresolved alerts for an event
func (r *AlertRepository) FindUnresolvedByEventID(eventID uuid.UUID) ([]models.Alert, error) {
	var alerts []models.Alert
	err := r.db.Where("event_id = ? AND resolved = ?", eventID, false).Order("created_at DESC").Find(&alerts).Error
	return alerts, err
}

// Resolve marks an alert as resolved
func (r *AlertRepository) Resolve(id uuid.UUID) error {
	now := time.Now()
	return r.db.Model(&models.Alert{}).Where("id = ?", id).Updates(map[string]interface{}{
		"resolved":     true,
		"resolved_at":  now,
	}).Error
}

// FindSOSByEventID finds all SOS alerts for an event
func (r *AlertRepository) FindSOSByEventID(eventID uuid.UUID) ([]models.Alert, error) {
	var alerts []models.Alert
	err := r.db.Where("event_id = ? AND type = ?", eventID, models.AlertTypeSOS).
		Order("created_at DESC").
		Find(&alerts).Error
	return alerts, err
}

// ChatMessageRepository handles database operations for ChatMessage model
type ChatMessageRepository struct {
	db *gorm.DB
}

// NewChatMessageRepository creates a new ChatMessageRepository
func NewChatMessageRepository(db *gorm.DB) *ChatMessageRepository {
	return &ChatMessageRepository{db: db}
}

// Create creates a new chat message
func (r *ChatMessageRepository) Create(message *models.ChatMessage) error {
	return r.db.Create(message).Error
}

// FindByEventID finds chat messages for an event
func (r *ChatMessageRepository) FindByEventID(eventID uuid.UUID, limit int, offset int) ([]models.ChatMessage, error) {
	var messages []models.ChatMessage
	err := r.db.Where("event_id = ?", eventID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&messages).Error
	return messages, err
}

// FindRecentByEventID finds recent chat messages for an event
func (r *ChatMessageRepository) FindRecentByEventID(eventID uuid.UUID, since time.Time) ([]models.ChatMessage, error) {
	var messages []models.ChatMessage
	err := r.db.Where("event_id = ? AND created_at >= ?", eventID, since).
		Order("created_at ASC").
		Find(&messages).Error
	return messages, err
}

// DeleteOld deletes chat messages older than specified time
func (r *ChatMessageRepository) DeleteOld(before time.Time) error {
	return r.db.Where("created_at < ?", before).Delete(&models.ChatMessage{}).Error
}
