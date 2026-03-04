package domain

import (
	"context"
	"time"
)

type User struct {
	ID        int64     `json:"id"`
	Balance   float64   `json:"balance"` // Using float64 for simplicity in this example, normally Decimal
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserRepository interface {
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByIDForUpdate(ctx context.Context, id int64) (*User, error)
	UpdateBalance(ctx context.Context, id int64, newBalance float64) error
}
