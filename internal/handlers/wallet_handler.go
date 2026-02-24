package handlers

import (
	"encoding/json"
	"money-tracker/internal/models"
	"money-tracker/internal/services"
	"net/http"
	"strings"
)

// WalletHandler handles wallet-related HTTP requests
type WalletHandler struct {
	walletService *services.WalletService
}

// NewWalletHandler creates a new wallet handler
func NewWalletHandler(walletService *services.WalletService) *WalletHandler {
	return &WalletHandler{walletService: walletService}
}

// CreateWallet godoc
// @Summary Create a new wallet
// @Description Create a new wallet for a user with name and optional currency (defaults to KES)
// @Tags wallets
// @Accept json
// @Produce json
// @Param wallet body models.CreateWalletRequest true "Wallet creation request"
// @Success 201 {object} models.Wallet "Wallet created successfully"
// @Failure 400 {object} ErrorResponse "Invalid input or validation error"
// @Failure 404 {object} ErrorResponse "User not found"
// @Failure 409 {object} ErrorResponse "Wallet name already exists for this user"
// @Router /wallets [post]
func (h *WalletHandler) CreateWallet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.CreateWalletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	wallet, err := h.walletService.CreateWallet(r.Context(), req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			respondError(w, http.StatusConflict, "wallet name already exists for this user")
			return
		}
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, wallet)
}

// GetWalletDetails godoc
// @Summary Get wallet details
// @Description Get wallet details including balance (computed from transactions) and all transactions
// @Tags wallets
// @Produce json
// @Param id path string true "Wallet ID (UUID)"
// @Success 200 {object} models.WalletDetails "Wallet details with balance and transactions"
// @Failure 400 {object} ErrorResponse "Invalid wallet ID format"
// @Failure 404 {object} ErrorResponse "Wallet not found"
// @Router /wallets/{id} [get]
func (h *WalletHandler) GetWalletDetails(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Extract ID from path
	path := strings.TrimPrefix(r.URL.Path, "/wallets/")
	id := strings.TrimSpace(path)

	if id == "" {
		respondError(w, http.StatusBadRequest, "wallet ID is required")
		return
	}

	details, err := h.walletService.GetWalletDetails(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "wallet not found")
			return
		}
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, details)
}
