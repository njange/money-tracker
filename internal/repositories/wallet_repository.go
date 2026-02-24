package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"money-tracker/internal/models"

	"github.com/google/uuid"
)

// WalletRepository handles wallet data access
type WalletRepository struct {
	db *sql.DB
}

// NewWalletRepository creates a new wallet repository
func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

// Create creates a new wallet
func (r *WalletRepository) Create(ctx context.Context, req models.CreateWalletRequest) (*models.Wallet, error) {
	wallet := &models.Wallet{
		ID:       uuid.New().String(),
		UserID:   req.UserID,
		Name:     req.Name,
		Currency: req.Currency,
	}

	// Default currency to KES if not provided
	if wallet.Currency == "" {
		wallet.Currency = "KES"
	}

	query := `
		INSERT INTO wallets (id, user_id, name, currency)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`

	err := r.db.QueryRowContext(ctx, query, wallet.ID, wallet.UserID, wallet.Name, wallet.Currency).Scan(&wallet.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create wallet: %w", err)
	}

	return wallet, nil
}

// GetByID retrieves a wallet by ID
func (r *WalletRepository) GetByID(ctx context.Context, id string) (*models.Wallet, error) {
	wallet := &models.Wallet{}

	query := `
		SELECT id, user_id, name, currency, created_at
		FROM wallets
		WHERE id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.Name,
		&wallet.Currency,
		&wallet.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("wallet not found")
		}
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return wallet, nil
}

// GetDetailsByID retrieves wallet details with balance and transactions
// Balance is computed via SQL aggregation
func (r *WalletRepository) GetDetailsByID(ctx context.Context, id string) (*models.WalletDetails, error) {
	// Get wallet with computed balance
	details := &models.WalletDetails{}

	query := `
		SELECT 
			w.id,
			w.user_id,
			w.name,
			w.currency,
			w.created_at,
			COALESCE(
				SUM(CASE 
					WHEN t.type = 'income' THEN t.amount
					WHEN t.type = 'expense' THEN -t.amount
					ELSE 0
				END),
				0
			) AS balance
		FROM wallets w
		LEFT JOIN transactions t ON w.id = t.wallet_id
		WHERE w.id = $1
		GROUP BY w.id, w.user_id, w.name, w.currency, w.created_at
	`

	var balance string
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&details.ID,
		&details.UserID,
		&details.Name,
		&details.Currency,
		&details.CreatedAt,
		&balance,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("wallet not found")
		}
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	details.Balance = balance

	// Get all transactions for this wallet
	txQuery := `
		SELECT id, wallet_id, type, amount, description, created_at
		FROM transactions
		WHERE wallet_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, txQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}
	defer rows.Close()

	details.Transactions = []models.Transaction{}
	for rows.Next() {
		var tx models.Transaction
		err := rows.Scan(
			&tx.ID,
			&tx.WalletID,
			&tx.Type,
			&tx.Amount,
			&tx.Description,
			&tx.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		details.Transactions = append(details.Transactions, tx)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transactions: %w", err)
	}

	return details, nil
}
