package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"money-tracker/internal/models"

	"github.com/google/uuid"
)

// UserRepository handles user data access
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	user := &models.User{
		ID:    uuid.New().String(),
		Name:  req.Name,
		Email: req.Email,
	}

	query := `
		INSERT INTO users (id, name, email)
		VALUES ($1, $2, $3)
		RETURNING created_at
	`

	err := r.db.QueryRowContext(ctx, query, user.ID, user.Name, user.Email).Scan(&user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	user := &models.User{}

	query := `
		SELECT id, name, email, created_at
		FROM users
		WHERE id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetProfileByID retrieves a user profile with all wallets and balances
// Balance computation is done via SQL aggregation
func (r *UserRepository) GetProfileByID(ctx context.Context, id string) (*models.UserProfile, error) {
	// First, get the user
	user, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	profile := &models.UserProfile{
		User:    *user,
		Wallets: []models.WalletWithBalance{},
	}

	// Get all wallets with their balances computed via SQL aggregation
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
		WHERE w.user_id = $1
		GROUP BY w.id, w.user_id, w.name, w.currency, w.created_at
		ORDER BY w.created_at
	`

	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallets: %w", err)
	}
	defer rows.Close()

	var overallBalance sql.NullString
	overallBalanceSum := "0"

	for rows.Next() {
		var wallet models.WalletWithBalance
		var balance string

		err := rows.Scan(
			&wallet.ID,
			&wallet.UserID,
			&wallet.Name,
			&wallet.Currency,
			&wallet.CreatedAt,
			&balance,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan wallet: %w", err)
		}

		wallet.Balance = balance
		profile.Wallets = append(profile.Wallets, wallet)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating wallets: %w", err)
	}

	// Calculate overall balance across all wallets via SQL
	overallQuery := `
		SELECT COALESCE(
			SUM(CASE 
				WHEN t.type = 'income' THEN t.amount
				WHEN t.type = 'expense' THEN -t.amount
				ELSE 0
			END),
			0
		) AS overall_balance
		FROM wallets w
		LEFT JOIN transactions t ON w.id = t.wallet_id
		WHERE w.user_id = $1
	`

	err = r.db.QueryRowContext(ctx, overallQuery, id).Scan(&overallBalance)
	if err != nil {
		return nil, fmt.Errorf("failed to compute overall balance: %w", err)
	}

	if overallBalance.Valid {
		overallBalanceSum = overallBalance.String
	}

	profile.OverallBalance = overallBalanceSum

	return profile, nil
}
