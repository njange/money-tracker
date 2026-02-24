package models

import "time"

// User represents a user in the system
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     *string   `json:"email,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// UserProfile represents a user with all their wallets and balances
type UserProfile struct {
	User
	Wallets        []WalletWithBalance `json:"wallets"`
	OverallBalance string              `json:"overall_balance"` // Using string for decimal representation
}

// CreateUserRequest represents the request to create a user
type CreateUserRequest struct {
	Name  string  `json:"name"`
	Email *string `json:"email,omitempty"`
}
