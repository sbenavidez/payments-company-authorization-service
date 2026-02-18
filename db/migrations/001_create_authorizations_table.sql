-- Migration: Create authorizations table
-- Description: Initial schema for authorization service

CREATE TABLE IF NOT EXISTS authorizations (
    id VARCHAR(36) PRIMARY KEY,
    transaction_id VARCHAR(36) NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    card_number VARCHAR(19) NOT NULL,
    card_number_masked VARCHAR(19),
    card_expiry VARCHAR(7) NOT NULL,
    card_holder_name VARCHAR(100),
    merchant_id VARCHAR(50) NOT NULL,
    merchant_name VARCHAR(100),
    merchant_category VARCHAR(10),
    status VARCHAR(30) NOT NULL DEFAULT 'PENDING',
    authorization_code VARCHAR(10),
    response_code VARCHAR(5),
    response_message VARCHAR(255),
    network_authorizer VARCHAR(50),
    request_timestamp TIMESTAMP NOT NULL,
    response_timestamp TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_transaction_id (transaction_id),
    INDEX idx_merchant_id (merchant_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Add comment for table documentation
ALTER TABLE authorizations COMMENT = 'Stores authorization requests and responses for payment transactions';
