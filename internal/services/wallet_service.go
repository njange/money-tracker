package services

import (
	"context"
	"fmt"
	"money-tracker/internal/models"
	"money-tracker/internal/repositories"
	"strings"

	"github.com/google/uuid"
)

// WalletService handles wallet business logic
type WalletService struct {
	walletRepo *repositories.WalletRepository
	userRepo   *repositories.UserRepository
}

// NewWalletService creates a new wallet service
func NewWalletService(walletRepo *repositories.WalletRepository, userRepo *repositories.UserRepository) *WalletService {
	return &WalletService{
		walletRepo: walletRepo,
		userRepo:   userRepo,
	}
}

// CreateWallet creates a new wallet with validation
func (s *WalletService) CreateWallet(ctx context.Context, req models.CreateWalletRequest) (*models.Wallet, error) {
	// Validate user ID
	if _, err := uuid.Parse(req.UserID); err != nil {
		return nil, fmt.Errorf("invalid user ID format")
	}

	// Verify user exists
	_, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Validate name
	if strings.TrimSpace(req.Name) == "" {
		return nil, fmt.Errorf("wallet name is required")
	}
	req.Name = strings.TrimSpace(req.Name)

	// Validate currency (basic 3-letter code validation)
	if req.Currency != "" {
		req.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))
		if len(req.Currency) != 3 {
			return nil, fmt.Errorf("currency must be a 3-letter code")
		}
	}

	return s.walletRepo.Create(ctx, req)
}

// GetWalletDetails retrieves wallet details with balance and transactions
func (s *WalletService) GetWalletDetails(ctx context.Context, id string) (*models.WalletDetails, error) {
	// Validate UUID
	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("invalid wallet ID format")
	}

	return s.walletRepo.GetDetailsByID(ctx, id)
}
