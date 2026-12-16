package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/config"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/database"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/database/seeders"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/admin"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/analytics"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/auth"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/budget"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/category"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/currency"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/middleware"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/internal/transaction"
	"github.com/Gaerowes/FP_PemWeb_PersonalExpenseTracker/routes"
)

func main() {
	// Load application configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database, run migrations, and seed default categories
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := database.RunMigrations(ctx, db); err != nil {
		log.Fatalf("Database migration error: %v", err)
	}

	if err := seeders.SeedDefaultCategories(ctx, db); err != nil {
		log.Fatalf("Database seeder error: %v", err)
	}

	// Initialize authentication dependencies
	authRepo := auth.NewMySQLUserRepository(db)
	sessionManager := auth.NewSessionManager()
	authService := auth.NewService(authRepo, sessionManager)
	authHandler := auth.NewHandler(authService, sessionManager)

	// Initialize admin dependencies
	adminRepo := admin.NewMySQLRepository(db)
	adminService := admin.NewService(adminRepo)
	adminHandler := admin.NewHandler(adminService)

	// Initialize category dependencies
	categoryRepo := category.NewMySQLRepository(db)
	categoryService := category.NewService(categoryRepo)
	categoryHandler := category.NewHandler(categoryService)

	// Initialize analytics dependencies
	analyticsRepo := analytics.NewMySQLRepository(db)
	analyticsService := analytics.NewService(analyticsRepo)
	analyticsHandler := analytics.NewHandler(analyticsService)

	// Initialize transaction dependencies
	transactionRepo := transaction.NewMySQLRepository(db)
	transactionService := transaction.NewService(transactionRepo, categoryRepo)
	transactionHandler := transaction.NewHandler(transactionService)

	// Initialize budget dependencies
	budgetRepo := budget.NewMySQLRepository(db)
	budgetService := budget.NewService(budgetRepo, categoryRepo)
	budgetHandler := budget.NewHandler(budgetService)

	// Initialize HTTP router
	mux := http.NewServeMux()

	routes.Register(
		mux,
		sessionManager,
		authHandler,
		categoryHandler,
		analyticsHandler,
		transactionHandler,
		budgetHandler,
		authService,
	)

	// Register administrator-only routes
	admin.RegisterRoutes(
		mux,
		adminHandler,
		sessionManager,
		authService,
		authService,
	)

	// Initialize currency service and handler
	currencyClient := currency.NewFrankfurterClient()
	currencyService := currency.NewCurrencyService(currencyClient)
	currencyHandler := currency.NewHandler(currencyService)

	// Register currency API routes
	currencyHandler.RegisterRoutes(mux)

	// Temporary health check endpoint
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintln(w, "Personal Expense Tracker is running!")
	})

	// Configure HTTP server
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           middleware.CORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Start server
	log.Printf("Server running on port %s", cfg.AppPort)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
