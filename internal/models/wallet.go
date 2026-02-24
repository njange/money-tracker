package models

import "time"

// Wallet represents a wallet in the system
type Wallet struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

// WalletWithBalance represents a wallet with its computed balance
type WalletWithBalance struct {
	Wallet
	Balance string `json:"balance"` // Using string for decimal representation
}

// WalletDetails represents a wallet with balance and all transactions
type WalletDetails struct {
	WalletWithBalance
	Transactions []Transaction `json:"transactions"`
}

// CreateWalletRequest represents the request to create a wallet
type CreateWalletRequest struct {
	UserID   string `json:"user_id"`
	Name     string `json:"name"`
	Currency string `json:"currency,omitempty"`
}
