CREATE TYPE withdrawal_status AS ENUM ('pending', 'completed', 'failed');

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    balance NUMERIC(20,8) NOT NULL DEFAULT 0,
    currency VARCHAR(10) NOT NULL DEFAULT 'USDT',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE withdrawals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES users(id),
    amount NUMERIC(20,8) NOT NULL,
    currency VARCHAR(10) NOT NULL,
    destination TEXT NOT NULL,
    status withdrawal_status NOT NULL DEFAULT 'pending',
    idempotency_key TEXT UNIQUE NOT NULL,
    payload_hash TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE ledger_entries (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    amount NUMERIC(20,8) NOT NULL, -- negative for withdrawals
    reference_id UUID NOT NULL,
    entry_type VARCHAR(30) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Initial seed
INSERT INTO users (id, balance, currency) VALUES (1, 1000.00, 'USDT');
