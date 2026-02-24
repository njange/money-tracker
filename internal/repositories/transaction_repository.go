package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"money-tracker/internal/models"

	"github.com/google/uuid"
)

// TransactionRepository handles transaction data access
type TransactionRepository struct {
	db *sql.DB
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create creates a new transaction
// Transactions are immutable once created
func (r *TransactionRepository) Create(ctx context.Context, req models.CreateTransactionRequest) (*models.Transaction, error) {
	transaction := &models.Transaction{
		ID:          uuid.New().String(),
		WalletID:    req.WalletID,
		Type:        req.Type,
		Amount:      req.Amount,
		Description: req.Description,
	}

	query := `
		INSERT INTO transactions (id, wallet_id, type, amount, description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		transaction.ID,
		transaction.WalletID,
		transaction.Type,
		transaction.Amount,
		transaction.Description,
	).Scan(&transaction.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return transaction, nil
}
