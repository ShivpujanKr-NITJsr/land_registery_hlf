CREATE TABLE IF NOT EXISTS operator_admins (
    id VARCHAR(64) PRIMARY KEY,
    username VARCHAR(100) NOT NULL,
    email VARCHAR(160) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    license_no VARCHAR(64) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS operator_land_verifications (
    verification_id VARCHAR(64) PRIMARY KEY,
    land_id VARCHAR(64) NOT NULL,
    verified_by VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL,
    remarks TEXT,
    tx_id VARCHAR(128) DEFAULT '',
    verified_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS operator_transfer_queue (
    transfer_id VARCHAR(64) PRIMARY KEY,
    land_id VARCHAR(64) NOT NULL,
    from_owner_id VARCHAR(64) NOT NULL,
    to_owner_id VARCHAR(64) NOT NULL,
    to_owner_name VARCHAR(120) NOT NULL DEFAULT '',
    token_amount BIGINT NOT NULL,
    total_price DOUBLE NOT NULL,
    request_type VARCHAR(16) NOT NULL,
    status VARCHAR(32) NOT NULL,
    payment_id VARCHAR(64) DEFAULT '',
    payment_status VARCHAR(32) DEFAULT 'NONE',
    state_approved_by VARCHAR(64) DEFAULT '',
    operator_approved_by VARCHAR(64) DEFAULT '',
    remarks TEXT,
    tx_id VARCHAR(128) DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ledger_events (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    event_name VARCHAR(64) NOT NULL,
    tx_id VARCHAR(128) NOT NULL,
    block_number BIGINT UNSIGNED NOT NULL,
    payload_json LONGTEXT NOT NULL,
    processed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
