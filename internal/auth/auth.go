package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/EL-MehdiLoukach/golang-gin-api/internal/config"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/models"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/services"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/utils"
)

// AuthService handles authentication operations
type AuthService struct {
	userService *services.UserService
	jwtManager  *utils.JWTManager
	config      *config.Config
}

// NewAuthService creates a new authentication service
func NewAuthService(userService *services.UserService, jwtManager *utils.JWTManager, cfg *config.Config) *AuthService {
	return &AuthService{
		userService: userService,
		jwtManager:  jwtManager,
		config:      cfg,
	}
}

// Register registers a new user
func (s *AuthService) Register(ctx context.Context, req *models.UserCreateRequest) (*models.LoginResponse, error) {
	// Validate password strength
	if err := utils.ValidatePasswordStrength(req.Password); err != nil {
		return nil, err
	}

	// Create user
	user, err := s.userService.CreateUser(ctx, req)
	if err != nil {
		return nil, err
	}

	// Generate tokens
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &models.LoginResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    s.jwtManager.GetTokenDuration(),
	}, nil
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error) {
	// Get user by email
	user, err := s.userService.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Verify password
	if err := utils.CheckPassword(req.Password, user.PasswordHash); err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Generate tokens
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &models.LoginResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    s.jwtManager.GetTokenDuration(),
	}, nil
}

// RefreshToken refreshes an access token using a refresh token
func (s *AuthService) RefreshToken(ctx context.Context, req *models.RefreshTokenRequest) (*models.LoginResponse, error) {
	// Validate refresh token and get claims
	claims, err := s.jwtManager.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// Get user to ensure they still exist and are active
	user, err := s.userService.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Generate new access token
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate new refresh token
	newRefreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &models.LoginResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    s.jwtManager.GetTokenDuration(),
	}, nil
}

// ChangePassword changes a user's password
func (s *AuthService) ChangePassword(ctx context.Context, userID string, req *models.ChangePasswordRequest) error {
	// Convert user ID
	id, err := utils.ParseObjectID(userID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	// Validate new password strength
	if err := utils.ValidatePasswordStrength(req.NewPassword); err != nil {
		return err
	}

	// Change password
	return s.userService.ChangePassword(ctx, id, req.CurrentPassword, req.NewPassword)
}

// ValidateAPIKey validates an API key and returns the associated user
func (s *AuthService) ValidateAPIKey(ctx context.Context, apiKey string) (*models.User, error) {
	user, err := s.userService.GetUserByAPIKey(ctx, apiKey)
	if err != nil {
		return nil, errors.New("invalid API key")
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	return user, nil
}

// RegenerateAPIKey regenerates a user's API key
func (s *AuthService) RegenerateAPIKey(ctx context.Context, userID string) (string, error) {
	// Convert user ID
	id, err := utils.ParseObjectID(userID)
	if err != nil {
		return "", errors.New("invalid user ID")
	}

	return s.userService.RegenerateAPIKey(ctx, id)
}
