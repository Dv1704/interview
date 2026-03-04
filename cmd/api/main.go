package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/victor/withdrawal-service/internal/api/handlers"
	"github.com/victor/withdrawal-service/internal/api/middleware"
	"github.com/victor/withdrawal-service/internal/repository"
	"github.com/victor/withdrawal-service/internal/service"
)

func main() {
	// 1. Load config
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://user:password@localhost:5432/withdrawal_db?sslmode=disable"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 2. Initialize DB
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	// Wait for DB to be ready
	for i := 0; i < 10; i++ {
		if err := pool.Ping(ctx); err == nil {
			break
		}
		log.Printf("Waiting for database... %d/10", i+1)
		time.Sleep(2 * time.Second)
	}

	// 3. Wire up layers
	repo := repository.NewPostgresRepository(pool)
	svc := service.NewWithdrawalService(repo)
	h := handlers.NewWithdrawalHandler(svc)

	// 4. Routes
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// API Routes
	mux.HandleFunc("/v1/withdrawals", middleware.Auth(h.CreateWithdrawal))
	mux.HandleFunc("/v1/withdrawals/", middleware.Auth(h.GetWithdrawal))

	// 5. Start server
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      middleware.Logger(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Printf("Server starting on port %s...\n", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
