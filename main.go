package main

import (
	"fmt"
	"log"
	"money-tracker/internal/database"
	"money-tracker/internal/handlers"
	"money-tracker/internal/repositories"
	"money-tracker/internal/services"
	"net/http"
	"os"
	"strconv"
	"strings"

	_ "money-tracker/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Money Tracker API
// @version 1.0
// @description A backend-only RESTful API for tracking personal finances across multiple wallets. Balances are computed in real-time from transactions.
// @description
// @description **Core Principles:**
// @description - Balances are never stored, always computed from transactions
// @description - Transactions are immutable once created
// @description - All monetary values use decimal precision (no floats)
// @description - Database-enforced constraints for data integrity

// @contact.name Money Tracker API Support
// @contact.url https://github.com/yourrepo/money-tracker

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// @schemes http
// @produce json
// @consumes json

func main() {
	// Load configuration from environment variables
	dbConfig := database.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnvInt("DB_PORT", 5432),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "money_tracker"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}

	serverPort := getEnv("SERVER_PORT", "8080")

	// Connect to database
	log.Println("Connecting to database...")
	db, err := database.Connect(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Database connected successfully")

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	walletRepo := repositories.NewWalletRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)

	// Initialize services
	userService := services.NewUserService(userRepo)
	walletService := services.NewWalletService(walletRepo, userRepo)
	transactionService := services.NewTransactionService(transactionRepo, walletRepo)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)
	walletHandler := handlers.NewWalletHandler(walletService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	// Setup routes
	mux := http.NewServeMux()

	// User routes
	mux.HandleFunc("/users", userHandler.CreateUser)
	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users" || r.URL.Path == "/users/" {
			http.NotFound(w, r)
			return
		}
		userHandler.GetUserProfile(w, r)
	})

	// Wallet routes
	mux.HandleFunc("/wallets", walletHandler.CreateWallet)
	mux.HandleFunc("/wallets/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wallets" || r.URL.Path == "/wallets/" {
			http.NotFound(w, r)
			return
		}
		walletHandler.GetWalletDetails(w, r)
	})

	// Transaction routes
	mux.HandleFunc("/transactions", transactionHandler.CreateTransaction)

	// Swagger documentation
	mux.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Start server
	addr := fmt.Sprintf(":%s", serverPort)
	log.Printf("Server starting on %s", addr)
	log.Printf("Swagger documentation available at http://localhost:%s/swagger/index.html", serverPort)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return strings.TrimSpace(value)
}

// getEnvInt gets an integer environment variable or returns a default value
func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	intValue, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return defaultValue
	}
	return intValue
}
