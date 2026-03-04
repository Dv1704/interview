package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/victor/withdrawal-service/internal/domain"
	"github.com/victor/withdrawal-service/internal/repository"
)

type WithdrawalService struct {
	repo *repository.PostgresRepository
}

func NewWithdrawalService(repo *repository.PostgresRepository) *WithdrawalService {
	return &WithdrawalService{repo: repo}
}

type CreateWithdrawalRequest struct {
	UserID         int64   `json:"user_id"`
	Amount         float64 `json:"amount"`
	Currency       string  `json:"currency"`
	Destination    string  `json:"destination"`
	IdempotencyKey string  `json:"idempotency_key"`
}

func (s *WithdrawalService) CreateWithdrawal(ctx context.Context, req CreateWithdrawalRequest) (*domain.Withdrawal, error) {
	// 1. Validation
	if req.UserID <= 0 {
		return nil, fmt.Errorf("invalid user_id: %w", domain.ErrValidation)
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than zero: %w", domain.ErrValidation)
	}
	if req.Currency != "USDT" {
		return nil, fmt.Errorf("only USDT is supported: %w", domain.ErrValidation)
	}
	if req.Destination == "" {
		return nil, fmt.Errorf("destination is required: %w", domain.ErrValidation)
	}
	if req.IdempotencyKey == "" {
		return nil, fmt.Errorf("idempotency key is required: %w", domain.ErrValidation)
	}

	// 2. Idempotency Check
	payloadHash := s.calculatePayloadHash(req)
	existing, err := s.repo.GetByIdempotencyKey(ctx, req.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if existing.PayloadHash != payloadHash {
			return nil, fmt.Errorf("idempotency key conflict: different payload: %w", domain.ErrIdempotencyKeyConflict)
		}
		return existing, nil
	}

	// 3. Execution within Transaction
	var withdrawal *domain.Withdrawal
	err = s.repo.WithinTransaction(ctx, func(ctxTx context.Context) error {
		// a. Lock user balance row
		user, err := s.repo.GetByIDForUpdate(ctxTx, req.UserID)
		if err != nil {
			return err
		}

		// b. Check balance
		if user.Balance < req.Amount {
			return domain.ErrInsufficientBalance
		}

		// c. Update balance
		newBalance := user.Balance - req.Amount
		if err := s.repo.UpdateBalance(ctxTx, req.UserID, newBalance); err != nil {
			return err
		}

		// d. Create withdrawal record
		withdrawal = &domain.Withdrawal{
			ID:             uuid.New(),
			UserID:         req.UserID,
			Amount:         req.Amount,
			Currency:       req.Currency,
			Destination:    req.Destination,
			Status:         domain.StatusPending,
			IdempotencyKey: req.IdempotencyKey,
			PayloadHash:    payloadHash,
		}
		if err := s.repo.Create(ctxTx, withdrawal); err != nil {
			return err
		}

		// e. Create ledger entry
		if err := s.repo.CreateLedgerEntry(ctxTx, req.UserID, -req.Amount, withdrawal.ID, "withdrawal_request"); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return withdrawal, nil
}

func (s *WithdrawalService) GetWithdrawal(ctx context.Context, id uuid.UUID) (*domain.Withdrawal, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *WithdrawalService) calculatePayloadHash(req CreateWithdrawalRequest) string {
	// We only hash the parts that matter for idempotency comparison
	// as per requirements: "same idempotency_key + same payload"
	relevantData := struct {
		UserID      int64   `json:"user_id"`
		Amount      float64 `json:"amount"`
		Currency    string  `json:"currency"`
		Destination string  `json:"destination"`
	}{
		UserID:      req.UserID,
		Amount:      req.Amount,
		Currency:    req.Currency,
		Destination: req.Destination,
	}

	b, _ := json.Marshal(relevantData)
	hash := sha256.Sum256(b)
	return hex.EncodeToString(hash[:])
}
