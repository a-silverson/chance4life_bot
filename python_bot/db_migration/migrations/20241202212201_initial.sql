-- +goose Up
CREATE TABLE users (
    id  SERIAL PRIMARY KEY,
    telegram_id BIGINT UNIQUE NOT NULL,
    first_name VARCHAR,
    last_name VARCHAR,
    username VARCHAR,
    profession VARCHAR,
    full_name VARCHAR,
    phone_number VARCHAR,
    status VARCHAR CHECK (status IN ('LEAD', 'VERIFICATION', 'INCOME_VERIFICATION', 'REGISTERED'))
);

CREATE TABLE documents (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    document_type VARCHAR NOT NULL CHECK (document_type IN ('driver_licence', 'aggregator_verification', 'aggregator_income')),
    status VARCHAR NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'rejected', 'approved', 'error')),
    aggregator_type VARCHAR DEFAULT 'none' CHECK (aggregator_type IN ('Indrive', 'Yango', 'Uber', 'none')),
    file_path VARCHAR NOT NULL
);

CREATE TABLE balances (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    balance_value FLOAT DEFAULT 0.0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE balance_operations (
    id SERIAL PRIMARY KEY,
    balance_id INTEGER NOT NULL REFERENCES balances(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    operation_type VARCHAR,
    value FLOAT DEFAULT 0.0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE aggregators (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_name VARCHAR NOT NULL,
    identity_flag BOOLEAN DEFAULT FALSE,
    income_verification_dates TEXT DEFAULT '[]'
);

CREATE TABLE withdrawals (
    id SERIAL PRIMARY KEY +100,
    client_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    value FLOAT DEFAULT 0.0,
    status VARCHAR,
    decision_date TIMESTAMP,
    closed_date TIMESTAMP,
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE support_topics (
    id SERIAL PRIMARY KEY,
    user_id INTEGER UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    support_topic_id INTEGER,
    user_chat_id INTEGER
);

CREATE TABLE withdrawals_logs (
    id SERIAL PRIMARY KEY,
    client_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    withdrawals_id INTEGER REFERENCES withdrawals(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    status VARCHAR
);

CREATE OR REPLACE FUNCTION log_withdrawal_changes()
RETURNS TRIGGER AS $log_withdrawal_changes$
BEGIN
    INSERT INTO withdrawals_logs (client_id, withdrawals_id, created_at, status)
    VALUES (NEW.client_id, NEW.id, NOW(), NEW.status);
    RETURN NEW;
END;$log_withdrawal_changes$ LANGUAGE PLPGSQL;


CREATE TRIGGER update_withdrawals
    AFTER INSERT OR UPDATE OR DELETE
    ON withdrawals
    FOR EACH ROW
    EXECUTE FUNCTION log_withdrawal_changes();


-- +goose Down
DROP TRIGGER IF EXISTS update_withdrawals ON withdrawals;
DROP FUNCTION IF EXISTS log_withdrawal_changes;
DROP TABLE IF EXISTS withdrawals_logs;
DROP TABLE IF EXISTS support_topics;
DROP TABLE IF EXISTS withdrawals;
DROP TABLE IF EXISTS aggregators;
DROP TABLE IF EXISTS balance_operations;
DROP TABLE IF EXISTS balances;
DROP TABLE IF EXISTS documents;
DROP TABLE IF EXISTS users;

