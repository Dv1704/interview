# Withdrawal Service

A robust backend service for handling user withdrawals with strict consistency and idempotency requirements.

## Tech Stack
- **Go 1.22+**
- **PostgreSQL 14+**
- **Docker Compose**
- **pgx** (Postgres driver)

## Getting Started

### Prerequisites
- Docker and Docker Compose
- Go 1.22+ (for running tests locally)

### Running the Service
1.  **Start PostgreSQL**:
    ```bash
    make up
    ```
2.  **Run Migrations**:
    ```bash
    make migrate
    ```
3.  **Start the API**:
    ```bash
    make run
    ```
    The server will start on `localhost:8080`.

## API Documentation

### POST /v1/withdrawals
Creates a new withdrawal request.
- **Auth**: Bearer token (default: `fixed-secret-token`)
- **Body**:
    ```json
    {
      "user_id": 1,
      "amount": 100.00,
      "currency": "USDT",
      "destination": "0x123...",
      "idempotency_key": "unique-key-123"
    }
    ```
- **Responses**:
    - `201 Created`: Withdrawal created successfully.
    - `400 Bad Request`: Invalid input or amount <= 0.
    - `401 Unauthorized`: Missing or invalid token.
    - `409 Conflict`: Insufficient balance.
    - `422 Unprocessable Entity`: Idempotency key conflict with a different payload.

### GET /v1/withdrawals/{id}
Retrieves the status of a withdrawal.
- **Auth**: Bearer token
- **Responses**:
    - `200 OK`: Returns the withdrawal record.
    - `404 Not Found`: Withdrawal not found.

## Key Design Decisions

### 1. Consistency & Double Spending Prevention
To prevent double spending during concurrent requests, we use **PostgreSQL Row-Level Locking**:
- We start a database transaction.
- We execute `SELECT ... FROM users WHERE id = ? FOR UPDATE`. This locks the specific user row until the transaction ends.
- We then check the balance and proceed with the update. Any concurrent request for the same user id will block at the `FOR UPDATE` line until the first transaction commits or rolls back.

### 2. Idempotency
We use a persistent idempotency mechanism:
- Each withdrawal request includes an `idempotency_key`.
- We store this key in the `withdrawals` table (with a unique constraint).
- We also store a SHA256 hash of the payload.
- Upon receiving a request:
    1. Check if the `idempotency_key` exists.
    2. If it exists, compare the current payload hash with the stored one.
    3. If they match, return the original result.
    4. If they don't match, return `422 Unprocessable Entity`.

### 3. Ledger (Optional requirement)
We implement a `ledger_entries` table to keep an immutable audit trail of all balance changes. Every withdrawal create a corresponding ledger entry within the same transaction.

### Running Tests
You can run all tests using the Makefile:
```bash
make test
```
Individual package tests:
```bash
go test -v ./internal/service/...
```
*Note: Tests require a running PostgreSQL instance. The test suite uses the database URL from the `TEST_DATABASE_URL` environment variable, defaulting to `postgres://user:password@localhost:5432/withdrawal_db?sslmode=disable`.*
Minumum coverage:
- [x] Successful withdrawal
- [x] Insufficient balance
- [x] Idempotency (same payload)
- [x] Idempotency (different payload)
- [x] Concurrency (parallel requests for the same balance)
