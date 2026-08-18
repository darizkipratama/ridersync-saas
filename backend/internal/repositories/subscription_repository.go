package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/ridesync-saas/backend/internal/models"
	"gorm.io/gorm"
)

// SubscriptionRepository handles database operations for Subscription model
type SubscriptionRepository struct {
	db *gorm.DB
}

// NewSubscriptionRepository creates a new SubscriptionRepository
func NewSubscriptionRepository(db *gorm.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

// Create creates a new subscription
func (r *SubscriptionRepository) Create(subscription *models.Subscription) error {
	return r.db.Create(subscription).Error
}

// FindByID finds a subscription by ID
func (r *SubscriptionRepository) FindByID(id uuid.UUID) (*models.Subscription, error) {
	var sub models.Subscription
	err := r.db.First(&sub, id).Error
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

//FindByOrganizerID finds a subscription by organizer ID
func (r *SubscriptionRepository) FindByOrganizerID(organizerID uuid.UUID) (*models.Subscription, error) {
	var sub models.Subscription
	err := r.db.Where("organizer_id = ?", organizerID).Order("created_at DESC").First(&sub).Error
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// Update updates a subscription
func (r *SubscriptionRepository) Update(subscription *models.Subscription) error {
	return r.db.Save(subscription).Error
}

// Cancel cancels a subscription
func (r *SubscriptionRepository) Cancel(id uuid.UUID) error {
	now := time.Now()
	return r.db.Model(&models.Subscription{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":       "cancelled",
		"cancelled_at": now,
	}).Error
}

// FindActiveSubscriptions finds all active subscriptions
func (r *SubscriptionRepository) FindActiveSubscriptions() ([]models.Subscription, error) {
	var subs []models.Subscription
	err := r.db.Where("status = ?", "active").Find(&subs).Error
	return subs, err
}

// OrganizerProfileRepository handles database operations for OrganizerProfile model
type OrganizerProfileRepository struct {
	db *gorm.DB
}

// NewOrganizerProfileRepository creates a new OrganizerProfileRepository
func NewOrganizerProfileRepository(db *gorm.DB) *OrganizerProfileRepository {
	return &OrganizerProfileRepository{db: db}
}

// Create creates a new organizer profile
func (r *OrganizerProfileRepository) Create(profile *models.OrganizerProfile) error {
	return r.db.Create(profile).Error
}

// FindByUserID finds an organizer profile by user ID
func (r *OrganizerProfileRepository) FindByUserID(userID uuid.UUID) (*models.OrganizerProfile, error) {
	var profile models.OrganizerProfile
	err := r.db.Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// Update updates an organizer profile
func (r *OrganizerProfileRepository) Update(profile *models.OrganizerProfile) error {
	return r.db.Save(profile).Error
}
