package models

import "time"

// TransactionType represents the type of transaction
type TransactionType string

const (
	TransactionTypeIncome  TransactionType = "income"
	TransactionTypeExpense TransactionType = "expense"
)

// Transaction represents a transaction in the system
type Transaction struct {
	ID          string          `json:"id"`
	WalletID    string          `json:"wallet_id"`
	Type        TransactionType `json:"type"`
	Amount      string          `json:"amount"` // Using string for decimal representation
	Description *string         `json:"description,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

// CreateTransactionRequest represents the request to create a transaction
type CreateTransactionRequest struct {
	WalletID    string          `json:"wallet_id"`
	Type        TransactionType `json:"type"`
	Amount      string          `json:"amount"` // Using string for decimal representation
	Description *string         `json:"description,omitempty"`
}
