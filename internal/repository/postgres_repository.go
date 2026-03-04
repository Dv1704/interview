package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/victor/withdrawal-service/internal/domain"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// User methods

func (r *PostgresRepository) GetUserByID(ctx context.Context, id int64) (*domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx, "SELECT id, balance, currency, created_at, updated_at FROM users WHERE id = $1", id).
		Scan(&u.ID, &u.Balance, &u.Currency, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, err
	}
	return &u, nil
}

func (r *PostgresRepository) GetByIDForUpdate(ctx context.Context, id int64) (*domain.User, error) {
	tx, ok := ctx.Value("tx").(pgx.Tx)
	if !ok {
		return nil, errors.New("method must be called within a transaction context")
	}

	var u domain.User
	err := tx.QueryRow(ctx, "SELECT id, balance, currency, created_at, updated_at FROM users WHERE id = $1 FOR UPDATE", id).
		Scan(&u.ID, &u.Balance, &u.Currency, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, err
	}
	return &u, nil
}

func (r *PostgresRepository) UpdateBalance(ctx context.Context, id int64, newBalance float64) error {
	tx, ok := ctx.Value("tx").(pgx.Tx)
	var err error
	if ok {
		_, err = tx.Exec(ctx, "UPDATE users SET balance = $1, updated_at = NOW() WHERE id = $2", newBalance, id)
	} else {
		_, err = r.pool.Exec(ctx, "UPDATE users SET balance = $1, updated_at = NOW() WHERE id = $2", newBalance, id)
	}
	return err
}

// Withdrawal methods

func (r *PostgresRepository) Create(ctx context.Context, w *domain.Withdrawal) error {
	tx, ok := ctx.Value("tx").(pgx.Tx)
	q := `INSERT INTO withdrawals (id, user_id, amount, currency, destination, status, idempotency_key, payload_hash)
	      VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING created_at, updated_at`

	var err error
	if ok {
		err = tx.QueryRow(ctx, q, w.ID, w.UserID, w.Amount, w.Currency, w.Destination, w.Status, w.IdempotencyKey, w.PayloadHash).
			Scan(&w.CreatedAt, &w.UpdatedAt)
	} else {
		err = r.pool.QueryRow(ctx, q, w.ID, w.UserID, w.Amount, w.Currency, w.Destination, w.Status, w.IdempotencyKey, w.PayloadHash).
			Scan(&w.CreatedAt, &w.UpdatedAt)
	}
	return err
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Withdrawal, error) {
	var w domain.Withdrawal
	err := r.pool.QueryRow(ctx, "SELECT id, user_id, amount, currency, destination, status, idempotency_key, payload_hash, created_at, updated_at FROM withdrawals WHERE id = $1", id).
		Scan(&w.ID, &w.UserID, &w.Amount, &w.Currency, &w.Destination, &w.Status, &w.IdempotencyKey, &w.PayloadHash, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrWithdrawalNotFound
		}
		return nil, err
	}
	return &w, nil
}

func (r *PostgresRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Withdrawal, error) {
	var w domain.Withdrawal
	err := r.pool.QueryRow(ctx, "SELECT id, user_id, amount, currency, destination, status, idempotency_key, payload_hash, created_at, updated_at FROM withdrawals WHERE idempotency_key = $1", key).
		Scan(&w.ID, &w.UserID, &w.Amount, &w.Currency, &w.Destination, &w.Status, &w.IdempotencyKey, &w.PayloadHash, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Not found is not an error here, it's a valid case for idempotency check
		}
		return nil, err
	}
	return &w, nil
}

// Ledger methods
func (r *PostgresRepository) CreateLedgerEntry(ctx context.Context, userID int64, amount float64, refID uuid.UUID, entryType string) error {
	tx, ok := ctx.Value("tx").(pgx.Tx)
	q := `INSERT INTO ledger_entries (user_id, amount, reference_id, entry_type) VALUES ($1, $2, $3, $4)`
	var err error
	if ok {
		_, err = tx.Exec(ctx, q, userID, amount, refID, entryType)
	} else {
		_, err = r.pool.Exec(ctx, q, userID, amount, refID, entryType)
	}
	return err
}

// WithinTransaction executes the provided function within a database transaction.
func (r *PostgresRepository) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()

	ctxWithTx := context.WithValue(ctx, "tx", tx)
	if err := fn(ctxWithTx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	return tx.Commit(ctx)
}
