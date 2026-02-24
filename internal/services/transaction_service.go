package services

import (
	"context"
	"fmt"
	"money-tracker/internal/models"
	"money-tracker/internal/repositories"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TransactionService handles transaction business logic
type TransactionService struct {
	transactionRepo *repositories.TransactionRepository
	walletRepo      *repositories.WalletRepository
}

// NewTransactionService creates a new transaction service
func NewTransactionService(transactionRepo *repositories.TransactionRepository, walletRepo *repositories.WalletRepository) *TransactionService {
	return &TransactionService{
		transactionRepo: transactionRepo,
		walletRepo:      walletRepo,
	}
}

// CreateTransaction creates a new transaction with validation
func (s *TransactionService) CreateTransaction(ctx context.Context, req models.CreateTransactionRequest) (*models.Transaction, error) {
	// Validate wallet ID
	if _, err := uuid.Parse(req.WalletID); err != nil {
		return nil, fmt.Errorf("invalid wallet ID format")
	}

	// Verify wallet exists
	_, err := s.walletRepo.GetByID(ctx, req.WalletID)
	if err != nil {
		return nil, fmt.Errorf("wallet not found")
	}

	// Validate transaction type
	if req.Type != models.TransactionTypeIncome && req.Type != models.TransactionTypeExpense {
		return nil, fmt.Errorf("invalid transaction type: must be 'income' or 'expense'")
	}

	// Validate amount using decimal library
	amount, err := decimal.NewFromString(strings.TrimSpace(req.Amount))
	if err != nil {
		return nil, fmt.Errorf("invalid amount format: %w", err)
	}

	// Ensure amount is positive
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("amount must be positive")
	}

	// Store amount as string with proper decimal representation
	req.Amount = amount.String()

	// Trim description if provided
	if req.Description != nil {
		trimmed := strings.TrimSpace(*req.Description)
		if trimmed == "" {
			req.Description = nil
		} else {
			req.Description = &trimmed
		}
	}

	return s.transactionRepo.Create(ctx, req)
}
