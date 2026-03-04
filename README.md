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
To prevent double spending during concurrent requests, we use **PostgreSQL Pessimistic Locking** (`SELECT ... FOR UPDATE`):
- **Why?**: In a financial system, consistency is paramount. Pessimistic locking ensures that only one transaction can modify a user's balance at a time, preventing race conditions (double spending) before they occur. While Optimistic Locking (versioning) can be more performant for read-heavy systems with low contention, Pessimistic Locking is more robust for critical balance updates where we want to avoid transaction retries under high contention.
- **Implementation**:
    - We start a database transaction.
    - We execute `SELECT ... FROM users WHERE id = ? FOR UPDATE`. This locks the specific user row.
    - We check the balance and only then proceed with the update.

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

### 3. Ledger
We implement a `ledger_entries` table to keep an immutable audit trail of all balance changes. Every withdrawal creates a corresponding ledger entry within the same transaction.

## Assumptions
- **Single Currency**: The system currently only supports `USDT`. All balance checks and deductions are performed in this currency.
- **Single User Scoping**: While `user_id` is required, the current implementation assumes simple authentication where the token grants access to the API, and the caller provides the `user_id`. In a full production system, we would verify that the authenticated user matches the `user_id` in the request.
- **Finality**: Once a withdrawal request is successfully created (201 Created), it is considered "pending" in our system, and the funds are immediateley deducted to prevent over-withdrawal.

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
