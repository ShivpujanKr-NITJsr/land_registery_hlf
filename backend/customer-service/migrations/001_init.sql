CREATE TABLE IF NOT EXISTS customers (
    id VARCHAR(64) PRIMARY KEY,
    full_name VARCHAR(120) NOT NULL,
    email VARCHAR(160) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    phone VARCHAR(32) DEFAULT '',
    kyc_status VARCHAR(32) NOT NULL DEFAULT 'VERIFIED',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS lands_cache (
    land_id VARCHAR(64) PRIMARY KEY,
    parcel_number VARCHAR(64) NOT NULL,
    survey_number VARCHAR(64) NOT NULL DEFAULT '',
    title VARCHAR(180) NOT NULL,
    location VARCHAR(255) NOT NULL,
    district VARCHAR(120) NOT NULL DEFAULT '',
    state_name VARCHAR(120) NOT NULL DEFAULT '',
    area_sq_ft DOUBLE NOT NULL,
    valuation DOUBLE NOT NULL,
    price_per_token DOUBLE NOT NULL,
    total_tokens BIGINT NOT NULL,
    available_tokens BIGINT NOT NULL,
    token_symbol VARCHAR(64) NOT NULL,
    owner_id VARCHAR(64) NOT NULL,
    owner_name VARCHAR(120) NOT NULL,
    status VARCHAR(40) NOT NULL,
    details_json LONGTEXT,
    verified_by_state BOOLEAN NOT NULL DEFAULT TRUE,
    verified_by_operator BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS customer_tokens (
    token_id VARCHAR(140) PRIMARY KEY,
    land_id VARCHAR(64) NOT NULL,
    token_symbol VARCHAR(64) NOT NULL,
    owner_id VARCHAR(64) NOT NULL,
    owner_name VARCHAR(120) NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0,
    locked_balance BIGINT NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_owner (owner_id),
    INDEX idx_land (land_id)
);

CREATE TABLE IF NOT EXISTS customer_transfers (
    transfer_id VARCHAR(64) PRIMARY KEY,
    land_id VARCHAR(64) NOT NULL,
    from_owner_id VARCHAR(64) NOT NULL,
    to_owner_id VARCHAR(64) NOT NULL,
    to_owner_name VARCHAR(120) NOT NULL DEFAULT '',
    to_relation VARCHAR(32) DEFAULT 'BUYER',
    to_parent_owner_id VARCHAR(64) DEFAULT '',
    deed_number VARCHAR(64) DEFAULT '',
    token_amount BIGINT NOT NULL,
    total_price DOUBLE NOT NULL,
    request_type VARCHAR(16) NOT NULL,
    status VARCHAR(32) NOT NULL,
    payment_id VARCHAR(64) DEFAULT '',
    payment_status VARCHAR(32) DEFAULT 'NONE',
    state_approved_by VARCHAR(64) DEFAULT '',
    operator_approved_by VARCHAR(64) DEFAULT '',
    rejection_reason TEXT,
    tx_id VARCHAR(128) DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_from_owner (from_owner_id),
    INDEX idx_to_owner (to_owner_id)
);
