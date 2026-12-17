USE kite_lite;

CREATE TABLE accounts (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    external_id VARCHAR(64) NOT NULL,
    currency CHAR(3) NOT NULL,
    status VARCHAR(16) NOT NULL,
    created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uq_accounts_external_id (external_id)
) ENGINE=InnoDB;

CREATE TABLE instruments (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    exchange VARCHAR(32) NOT NULL,
    symbol VARCHAR(32) NOT NULL,
    name VARCHAR(128) NULL,
    currency CHAR(3) NOT NULL,
    status VARCHAR(16) NOT NULL,
    created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uq_instruments_exchange_symbol (exchange, symbol)
) ENGINE=InnoDB;

CREATE TABLE orders (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    account_id BIGINT UNSIGNED NOT NULL,
    instrument_id BIGINT UNSIGNED NOT NULL,
    client_order_id VARCHAR(64) NOT NULL,
    broker_order_id VARCHAR(64) NULL,
    side VARCHAR(4) NOT NULL,
    order_type VARCHAR(16) NOT NULL,
    quantity DECIMAL(20, 8) NOT NULL,
    limit_price DECIMAL(20, 8) NULL,
    status VARCHAR(16) NOT NULL,
    execution_venue VARCHAR(32) NOT NULL,
    submitted_at TIMESTAMP(6) NULL,
    terminal_at TIMESTAMP(6) NULL,
    created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uq_orders_client (account_id, client_order_id),
    UNIQUE KEY uq_orders_broker (broker_order_id),
    KEY ix_orders_account_created (account_id, created_at),
    KEY ix_orders_instrument_created (instrument_id, created_at),
    CONSTRAINT fk_orders_account FOREIGN KEY (account_id) REFERENCES accounts(id),
    CONSTRAINT fk_orders_instrument FOREIGN KEY (instrument_id) REFERENCES instruments(id),
    CONSTRAINT chk_orders_quantity CHECK (quantity > 0),
    CONSTRAINT chk_orders_limit CHECK (
        (order_type = 'MARKET' AND limit_price IS NULL)
        OR (order_type = 'LIMIT' AND limit_price IS NOT NULL AND limit_price > 0)
    )
) ENGINE=InnoDB;

CREATE TABLE executions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    order_id BIGINT UNSIGNED NOT NULL,
    quantity DECIMAL(20, 8) NOT NULL,
    price DECIMAL(20, 8) NOT NULL,
    executed_at TIMESTAMP(6) NOT NULL,
    source VARCHAR(32) NOT NULL,
    source_execution_id VARCHAR(64) NULL,
    created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uq_executions_source (source, source_execution_id),
    KEY ix_executions_order_executed (order_id, executed_at),
    CONSTRAINT fk_executions_order FOREIGN KEY (order_id) REFERENCES orders(id),
    CONSTRAINT chk_executions_quantity CHECK (quantity > 0),
    CONSTRAINT chk_executions_price CHECK (price > 0)
) ENGINE=InnoDB;

CREATE TABLE cash_ledger_entries (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    account_id BIGINT UNSIGNED NOT NULL,
    order_id BIGINT UNSIGNED NULL,
    execution_id BIGINT UNSIGNED NULL,
    entry_type VARCHAR(32) NOT NULL,
    amount DECIMAL(20, 8) NOT NULL,
    currency CHAR(3) NOT NULL,
    reference_id VARCHAR(64) NULL,
    created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uq_cash_ledger_reference (account_id, entry_type, reference_id),
    KEY ix_cash_ledger_account_created (account_id, created_at),
    CONSTRAINT fk_cash_ledger_account FOREIGN KEY (account_id) REFERENCES accounts(id),
    CONSTRAINT fk_cash_ledger_order FOREIGN KEY (order_id) REFERENCES orders(id),
    CONSTRAINT fk_cash_ledger_execution FOREIGN KEY (execution_id) REFERENCES executions(id),
    CONSTRAINT chk_cash_ledger_amount CHECK (amount <> 0)
) ENGINE=InnoDB;

CREATE TABLE positions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    account_id BIGINT UNSIGNED NOT NULL,
    instrument_id BIGINT UNSIGNED NOT NULL,
    quantity DECIMAL(20, 8) NOT NULL,
    average_cost DECIMAL(20, 8) NULL,
    updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uq_positions_account_instrument (account_id, instrument_id),
    CONSTRAINT fk_positions_account FOREIGN KEY (account_id) REFERENCES accounts(id),
    CONSTRAINT fk_positions_instrument FOREIGN KEY (instrument_id) REFERENCES instruments(id)
) ENGINE=InnoDB;
