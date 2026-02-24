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
)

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

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Start server
	addr := fmt.Sprintf(":%s", serverPort)
	log.Printf("Server starting on %s", addr)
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
