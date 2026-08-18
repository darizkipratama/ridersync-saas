package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a platform user (Organizer, Admin, or Rider)
type User struct {
	ID            uuid.UUID      `json:"id" gorm:"type:uuid;primary_key"`
	Email         string         `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash  string         `json:"-" gorm:"column:password_hash;not null"`
	FirstName     string         `json:"first_name" gorm:"column:first_name;not null"`
	LastName      string         `json:"last_name" gorm:"column:last_name;not null"`
	Phone         string         `json:"phone,omitempty"`
	Role          string         `json:"role" gorm:"not null"` // super_admin, organizer, marshal, rider
	EmailVerified bool           `json:"email_verified" gorm:"default:false"`
	IsActive      bool           `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// OrganizerProfile stores additional organizer-specific data
type OrganizerProfile struct {
	ID             uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	UserID         uuid.UUID `json:"user_id" gorm:"type:uuid;uniqueIndex;not null"`
	CompanyName    string    `json:"company_name,omitempty"`
	SubscriptionID uuid.UUID `json:"subscription_id,omitempty" gorm:"type:uuid"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Subscription represents a SaaS subscription plan
type Subscription struct {
	ID                uuid.UUID      `json:"id" gorm:"type:uuid;primary_key"`
	OrganizerID       uuid.UUID      `json:"organizer_id" gorm:"type:uuid;not null;index"`
	PlanType          string         `json:"plan_type" gorm:"not null"` // starter, pro, enterprise
	Status            string         `json:"status" gorm:"not null"`    // active, cancelled, past_due
	StripeCustomerID  string         `json:"stripe_customer_id,omitempty"`
	StripeSubID       string         `json:"stripe_sub_id,omitempty"`
	CurrentPeriodEnd  time.Time      `json:"current_period_end" gorm:"not null"`
	MaxEventsPerMonth int            `json:"max_events_per_month" gorm:"not null;default:1"`
	MaxParticipants   int            `json:"max_participants" gorm:"not null;default:100"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	CancelledAt       *time.Time     `json:"cancelled_at,omitempty"`
}

// Event represents a touring event
type Event struct {
	ID              uuid.UUID      `json:"id" gorm:"type:uuid;primary_key"`
	OrganizerID     uuid.UUID      `json:"organizer_id" gorm:"type:uuid;not null;index"`
	Name            string         `json:"name" gorm:"not null"`
	Description     string         `json:"description,omitempty"`
	StartDate       time.Time      `json:"start_date" gorm:"not null"`
	EndDate         time.Time      `json:"end_date" gorm:"not null"`
	Status          string         `json:"status" gorm:"not null;default:'draft';index"` // draft, active, completed, cancelled
	AccessCode      string         `json:"access_code" gorm:"uniqueIndex;not null"`
	MaxParticipants int            `json:"max_participants,omitempty"`
	MaxSpeedLimit   int            `json:"max_speed_limit,omitempty"` // km/h
	RouteGeoJSON    []byte         `json:"route_geojson,omitempty" gorm:"type:jsonb"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// Checkpoint represents a waypoint in an event route
type Checkpoint struct {
	ID          uuid.UUID  `json:"id" gorm:"type:uuid;primary_key"`
	EventID     uuid.UUID  `json:"event_id" gorm:"type:uuid;not null;index"`
	Name        string     `json:"name" gorm:"not null"`
	Type        string     `json:"type" gorm:"not null"` // start, rest_stop, checkpoint, finish
	Latitude    float64    `json:"latitude" gorm:"not null"`
	Longitude   float64    `json:"longitude" gorm:"not null"`
	Location    string     `json:"location,omitempty" gorm:"type:geography(POINT,4326)"` // PostGIS geography
	Order       int        `json:"order" gorm:"not null"`
	ArrivalTime *time.Time `json:"arrival_time,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// Participant represents a rider in an event
type Participant struct {
	ID               uuid.UUID  `json:"id" gorm:"type:uuid;primary_key"`
	EventID          uuid.UUID  `json:"event_id" gorm:"type:uuid;not null;index"`
	UserID           *uuid.UUID `json:"user_id,omitempty" gorm:"type:uuid;index"`
	BibNumber        string     `json:"bib_number" gorm:"not null"`
	FirstName        string     `json:"first_name" gorm:"not null"`
	LastName         string     `json:"last_name" gorm:"not null"`
	Email            string     `json:"email,omitempty"`
	Phone            string     `json:"phone" gorm:"not null"`
	EmergencyContact string     `json:"emergency_contact" gorm:"not null"`
	EmergencyPhone   string     `json:"emergency_phone" gorm:"not null"`
	BikeType         string     `json:"bike_type,omitempty"`
	BikeModel        string     `json:"bike_model,omitempty"`
	QRCode           string     `json:"qr_code" gorm:"uniqueIndex;not null"`
	WaiverSigned     bool       `json:"waiver_signed" gorm:"default:false"`
	JoinedAt         time.Time  `json:"joined_at"`
}

// Location represents real-time GPS location of a participant
type Location struct {
	ID            uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	ParticipantID uuid.UUID `json:"participant_id" gorm:"type:uuid;not null;index"`
	EventID       uuid.UUID `json:"event_id" gorm:"type:uuid;not null;index"`
	Latitude      float64   `json:"latitude" gorm:"not null"`
	Longitude     float64   `json:"longitude" gorm:"not null"`
	Altitude      float64   `json:"altitude,omitempty"`
	Speed         float64   `json:"speed,omitempty"` // km/h
	Heading       float64   `json:"heading,omitempty"`
	Accuracy      float64   `json:"accuracy,omitempty"`
	Timestamp     time.Time `json:"timestamp" gorm:"not null;index"`
}

// Alert represents an SOS or system alert
type Alert struct {
	ID            uuid.UUID  `json:"id" gorm:"type:uuid;primary_key"`
	EventID       uuid.UUID  `json:"event_id" gorm:"type:uuid;not null;index"`
	ParticipantID *uuid.UUID `json:"participant_id,omitempty" gorm:"type:uuid;index"`
	Type          string     `json:"type" gorm:"not null"` // sos, off_route, stopped, system
	Message       string     `json:"message" gorm:"not null"`
	Latitude      float64    `json:"latitude" gorm:"not null"`
	Longitude     float64    `json:"longitude" gorm:"not null"`
	Location      string     `json:"location,omitempty" gorm:"type:geography(POINT,4326)"` // PostGIS geography
	Resolved      bool       `json:"resolved" gorm:"default:false"`
	ResolvedAt    *time.Time `json:"resolved_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// ChatMessage represents a message in event chat
type ChatMessage struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	EventID     uuid.UUID `json:"event_id" gorm:"type:uuid;not null;index"`
	SenderID    uuid.UUID `json:"sender_id" gorm:"type:uuid;not null"`
	SenderName  string    `json:"sender_name" gorm:"not null"`
	Message     string    `json:"message" gorm:"not null"`
	MessageType string    `json:"message_type" gorm:"not null;default:'text'"`
	CreatedAt   time.Time `json:"created_at" gorm:"index"`
}

// RefreshToken stores JWT refresh tokens
type RefreshToken struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null;index"`
	Token     string    `json:"token" gorm:"uniqueIndex;not null"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
	Revoked   bool      `json:"revoked" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at"`
}

// UserRole constants
const (
	RoleSuperAdmin = "super_admin"
	RoleOrganizer  = "organizer"
	RoleMarshal    = "marshal"
	RoleRider      = "rider"
)

// Event status constants
const (
	EventStatusDraft     = "draft"
	EventStatusActive    = "active"
	EventStatusCompleted = "completed"
	EventStatusCancelled = "cancelled"
)

// Alert type constants
const (
	AlertTypeSOS       = "sos"
	AlertTypeOffRoute  = "off_route"
	AlertTypeStopped   = "stopped"
	AlertTypeSystem    = "system"
)
