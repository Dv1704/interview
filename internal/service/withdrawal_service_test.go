package service

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/victor/withdrawal-service/internal/domain"
	"github.com/victor/withdrawal-service/internal/repository"
)

func setupTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://user:password@localhost:5432/withdrawal_db?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("Failed to connect to test DB: %v", err)
	}

	// Clean up tables before tests
	_, _ = pool.Exec(ctx, "DELETE FROM ledger_entries")
	_, _ = pool.Exec(ctx, "DELETE FROM withdrawals")
	_, _ = pool.Exec(ctx, "DELETE FROM users WHERE id != 1") // Keep seed user
	_, _ = pool.Exec(ctx, "UPDATE users SET balance = 1000.00 WHERE id = 1")

	return pool, func() {
		pool.Close()
	}
}

func TestWithdrawalService_CreateWithdrawal(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := repository.NewPostgresRepository(pool)
	svc := NewWithdrawalService(repo)
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		req := CreateWithdrawalRequest{
			UserID:         1,
			Amount:         100.00,
			Currency:       "USDT",
			Destination:    "address_1",
			IdempotencyKey: "key_1",
		}
		w, err := svc.CreateWithdrawal(ctx, req)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if w.Amount != 100.00 {
			t.Errorf("Expected amount 100, got %f", w.Amount)
		}

		// Verify balance
		user, _ := repo.GetUserByID(ctx, 1)
		if user.Balance != 900.00 {
			t.Errorf("Expected balance 900, got %f", user.Balance)
		}
	})

	t.Run("InsufficientBalance", func(t *testing.T) {
		req := CreateWithdrawalRequest{
			UserID:         1,
			Amount:         2000.00,
			Currency:       "USDT",
			Destination:    "address_2",
			IdempotencyKey: "key_2",
		}
		_, err := svc.CreateWithdrawal(ctx, req)
		if err == nil || err.Error() != domain.ErrInsufficientBalance.Error() {
			t.Errorf("Expected insufficient balance error, got %v", err)
		}
	})

	t.Run("Idempotency_SamePayload", func(t *testing.T) {
		req := CreateWithdrawalRequest{
			UserID:         1,
			Amount:         50.00,
			Currency:       "USDT",
			Destination:    "address_3",
			IdempotencyKey: "key_3",
		}
		w1, err := svc.CreateWithdrawal(ctx, req)
		if err != nil {
			t.Fatalf("First request failed: %v", err)
		}

		w2, err := svc.CreateWithdrawal(ctx, req)
		if err != nil {
			t.Fatalf("Second request failed: %v", err)
		}

		if w1.ID != w2.ID {
			t.Errorf("Expected same withdrawal ID for idempotent request, got %s and %s", w1.ID, w2.ID)
		}
	})

	t.Run("Idempotency_DifferentPayload", func(t *testing.T) {
		key := "key_4"
		req1 := CreateWithdrawalRequest{
			UserID:         1,
			Amount:         50.00,
			Currency:       "USDT",
			Destination:    "address_4",
			IdempotencyKey: key,
		}
		_, _ = svc.CreateWithdrawal(ctx, req1)

		req2 := req1
		req2.Amount = 60.00
		_, err := svc.CreateWithdrawal(ctx, req2)
		if err == nil || !os.IsNotExist(err) && err.Error() == "" { // Check for conflict
			// We expect an error here
		}
		if err == nil {
			t.Errorf("Expected error for different payload with same key")
		}
	})

	t.Run("Concurrency", func(t *testing.T) {
		// Reset balance
		_, _ = pool.Exec(ctx, "UPDATE users SET balance = 100.00 WHERE id = 1")

		const numRequests = 10
		const withdrawalAmount = 20.00 // Total 200, but balance is 100. Only 5 should succeed.

		var wg sync.WaitGroup
		wg.Add(numRequests)

		results := make(chan error, numRequests)

		for i := 0; i < numRequests; i++ {
			go func(i int) {
				defer wg.Done()
				req := CreateWithdrawalRequest{
					UserID:         1,
					Amount:         withdrawalAmount,
					Currency:       "USDT",
					Destination:    "dest",
					IdempotencyKey: fmt.Sprintf("concurrent_%d", i),
				}
				_, err := svc.CreateWithdrawal(ctx, req)
				results <- err
			}(i)
		}

		wg.Wait()
		close(results)

		successCount := 0
		insufficientCount := 0
		for err := range results {
			if err == nil {
				successCount++
			} else if err.Error() == domain.ErrInsufficientBalance.Error() {
				insufficientCount++
			}
		}

		if successCount != 5 {
			t.Errorf("Expected 5 successful withdrawals, got %d", successCount)
		}
		if insufficientCount != 5 {
			t.Errorf("Expected 5 insufficient balance errors, got %d", insufficientCount)
		}

		// Verify final balance
		user, _ := repo.GetUserByID(ctx, 1)
		if user.Balance != 0.00 {
			t.Errorf("Expected final balance 0, got %f", user.Balance)
		}
	})
}
