package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInsufficientBalance    = errors.New("insufficient balance")
	ErrIdempotencyKeyConflict = errors.New("idempotency key conflict")
	ErrWithdrawalNotFound     = errors.New("withdrawal not found")
	ErrValidation             = errors.New("validation error")
)

type WithdrawalStatus string

const (
	StatusPending   WithdrawalStatus = "pending"
	StatusCompleted WithdrawalStatus = "completed"
	StatusFailed    WithdrawalStatus = "failed"
)

type Withdrawal struct {
	ID             uuid.UUID        `json:"id"`
	UserID         int64            `json:"user_id"`
	Amount         float64          `json:"amount"`
	Currency       string           `json:"currency"`
	Destination    string           `json:"destination"`
	Status         WithdrawalStatus `json:"status"`
	IdempotencyKey string           `json:"idempotency_key"`
	PayloadHash    string           `json:"payload_hash"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}

type WithdrawalRepository interface {
	Create(ctx context.Context, w *Withdrawal) error
	GetByID(ctx context.Context, id uuid.UUID) (*Withdrawal, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*Withdrawal, error)
}
