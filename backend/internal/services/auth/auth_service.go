package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/ridesync-saas/backend/internal/models"
	"github.com/ridesync-saas/backend/internal/repositories"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo           *repositories.UserRepository
	refreshTokenRepo   *repositories.RefreshTokenRepository
	jwtSecret          string
	jwtExpiration      time.Duration
	refreshExpiration  time.Duration
}

// AuthConfig holds configuration for AuthService
type AuthConfig struct {
	JWTSecret         string
	JWTExpiration     time.Duration
	RefreshExpiration time.Duration
}

// NewAuthService creates a new AuthService
func NewAuthService(
	userRepo *repositories.UserRepository,
	refreshTokenRepo *repositories.RefreshTokenRepository,
	cfg AuthConfig,
) *AuthService {
	return &AuthService{
		userRepo:          userRepo,
		refreshTokenRepo:  refreshTokenRepo,
		jwtSecret:         cfg.JWTSecret,
		jwtExpiration:     cfg.JWTExpiration,
		refreshExpiration: cfg.RefreshExpiration,
	}
}

// RegisterInput represents registration input
type RegisterInput struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
	Phone     string
	Role      string
}

// Register registers a new user
func (s *AuthService) Register(ctx context.Context, input RegisterInput) (*models.User, error) {
	// Check if email already exists
	existingUser, err := s.userRepo.FindByEmail(input.Email)
	if err == nil && existingUser != nil {
		return nil, ErrEmailExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Set default role
	role := input.Role
	if role == "" {
		role = models.RoleRider
	}

	// Create user
	user := &models.User{
		ID:           uuid.New(),
		Email:        input.Email,
		PasswordHash: string(hashedPassword),
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		Phone:        input.Phone,
		Role:         role,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// LoginInput represents login input
type LoginInput struct {
	Email    string
	Password string
}

// LoginResponse represents login response
type LoginResponse struct {
	User         *models.User
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(ctx context.Context, input LoginInput) (*LoginResponse, error) {
	// Find user
	user, err := s.userRepo.FindByEmail(input.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("user account is inactive")
	}

	// Generate tokens
	accessToken, expiresAt, err := s.GenerateAccessToken(user)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	refreshToken, err := s.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}

	return &LoginResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
	}, nil
}

// RefreshToken refreshes access token using refresh token
func (s *AuthService) RefreshToken(ctx context.Context, refreshTokenStr string) (*LoginResponse, error) {
	// Find refresh token
	token, err := s.refreshTokenRepo.FindByToken(refreshTokenStr)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// Check if token is revoked
	if token.Revoked {
		return nil, errors.New("refresh token has been revoked")
	}

	// Check if token is expired
	if token.ExpiresAt.Before(time.Now()) {
		s.refreshTokenRepo.Revoke(refreshTokenStr)
		return nil, errors.New("refresh token has expired")
	}

	// Find user
	user, err := s.userRepo.FindByID(token.UserID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Revoke old refresh token
	s.refreshTokenRepo.Revoke(refreshTokenStr)

	// Generate new tokens
	accessToken, expiresAt, err := s.GenerateAccessToken(user)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	newRefreshToken, err := s.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}

	return &LoginResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresAt:    expiresAt,
	}, nil
}

// Logout logs out a user by revoking all tokens
func (s *AuthService) Logout(ctx context.Context, userID uuid.UUID, refreshTokenStr string) error {
	// Revoke specific token if provided
	if refreshTokenStr != "" {
		s.refreshTokenRepo.Revoke(refreshTokenStr)
	}

	// Revoke all user tokens
	return s.refreshTokenRepo.RevokeAllUserTokens(userID)
}

// VerifyEmail verifies a user's email
func (s *AuthService) VerifyEmail(ctx context.Context, userID uuid.UUID) error {
	return s.userRepo.UpdateEmailVerified(userID)
}

// GetProfile gets user profile
func (s *AuthService) GetProfile(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// UpdateProfile updates user profile
func (s *AuthService) UpdateProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user.FirstName = firstName
	user.LastName = lastName
	user.Phone = phone

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

// ChangePassword changes user password
func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return ErrUserNotFound
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.New("invalid current password")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}

	user.PasswordHash = string(hashedPassword)
	return s.userRepo.Update(user)
}

// GenerateAccessToken generates a JWT access token (placeholder - implement actual JWT)
func (s *AuthService) GenerateAccessToken(user *models.User) (string, time.Time, error) {
	expiresAt := time.Now().Add(s.jwtExpiration)
	// TODO: Implement actual JWT generation
	token := "sample_access_token_" + user.ID.String()
	return token, expiresAt, nil
}

// GenerateRefreshToken generates and stores a refresh token
func (s *AuthService) GenerateRefreshToken(userID uuid.UUID) (string, error) {
	token := uuid.New().String()

	refreshToken := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		Token:     token,
		ExpiresAt: time.Now().Add(s.refreshExpiration),
	}

	if err := s.refreshTokenRepo.Create(refreshToken); err != nil {
		return "", err
	}

	return token, nil
}
