package handlers

import (
	"encoding/json"
	"money-tracker/internal/models"
	"money-tracker/internal/services"
	"net/http"
	"strings"
)

// TransactionHandler handles transaction-related HTTP requests
type TransactionHandler struct {
	transactionService *services.TransactionService
}

// NewTransactionHandler creates a new transaction handler
func NewTransactionHandler(transactionService *services.TransactionService) *TransactionHandler {
	return &TransactionHandler{transactionService: transactionService}
}

// CreateTransaction godoc
// @Summary Create a new transaction
// @Description Create a new transaction (income or expense) for a wallet. Transactions are immutable once created.
// @Tags transactions
// @Accept json
// @Produce json
// @Param transaction body models.CreateTransactionRequest true "Transaction creation request"
// @Success 201 {object} models.Transaction "Transaction created successfully"
// @Failure 400 {object} ErrorResponse "Invalid input, validation error, or amount not positive"
// @Failure 404 {object} ErrorResponse "Wallet not found"
// @Router /transactions [post]
func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	transaction, err := h.transactionService.CreateTransaction(r.Context(), req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "violates check constraint") || strings.Contains(err.Error(), "positive") {
			respondError(w, http.StatusBadRequest, "amount must be positive")
			return
		}
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, transaction)
}
