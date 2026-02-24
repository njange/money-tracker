package services

import (
	"context"
	"fmt"
	"money-tracker/internal/models"
	"money-tracker/internal/repositories"
	"strings"

	"github.com/google/uuid"
)

// UserService handles user business logic
type UserService struct {
	userRepo *repositories.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo *repositories.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// CreateUser creates a new user with validation
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	// Validate name
	if strings.TrimSpace(req.Name) == "" {
		return nil, fmt.Errorf("name is required")
	}

	// Validate email format if provided
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		email := strings.TrimSpace(*req.Email)
		if !isValidEmail(email) {
			return nil, fmt.Errorf("invalid email format")
		}
		req.Email = &email
	} else {
		req.Email = nil
	}

	// Trim name
	req.Name = strings.TrimSpace(req.Name)

	return s.userRepo.Create(ctx, req)
}

// GetUserProfile retrieves a user profile with all wallets and balances
func (s *UserService) GetUserProfile(ctx context.Context, id string) (*models.UserProfile, error) {
	// Validate UUID
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("invalid user ID format")
	}

	return s.userRepo.GetProfileByID(ctx, id)
}

// isValidEmail performs basic email validation
func isValidEmail(email string) bool {
	// Basic email validation
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	if !strings.Contains(email, "@") {
		return false
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 || len(parts[0]) == 0 || len(parts[1]) == 0 {
		return false
	}
	return strings.Contains(parts[1], ".")
}
