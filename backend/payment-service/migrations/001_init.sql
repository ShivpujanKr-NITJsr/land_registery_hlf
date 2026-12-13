CREATE TABLE IF NOT EXISTS wallets (
    owner_id VARCHAR(64) PRIMARY KEY,
    owner_name VARCHAR(120) NOT NULL DEFAULT '',
    currency VARCHAR(16) NOT NULL DEFAULT 'USD',
    available_balance DOUBLE NOT NULL DEFAULT 0,
    escrow_balance DOUBLE NOT NULL DEFAULT 0,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS payment_transactions (
    payment_id VARCHAR(64) PRIMARY KEY,
    transfer_id VARCHAR(64) DEFAULT '',
    from_owner_id VARCHAR(64) DEFAULT '',
    to_owner_id VARCHAR(64) DEFAULT '',
    amount DOUBLE NOT NULL,
    currency VARCHAR(16) NOT NULL DEFAULT 'USD',
    tx_type VARCHAR(32) NOT NULL, -- DEPOSIT, WITHDRAW, ESCROW_HOLD, ESCROW_RELEASE, ESCROW_REFUND
    status VARCHAR(32) NOT NULL,  -- HELD, SETTLED, REFUNDED, COMPLETED
    provider_name VARCHAR(64) NOT NULL DEFAULT 'MOCK_GATEWAY',
    provider_ref VARCHAR(128) DEFAULT '',
    remarks TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_transfer_id (transfer_id),
    INDEX idx_from_owner (from_owner_id),
    INDEX idx_to_owner (to_owner_id)
);
