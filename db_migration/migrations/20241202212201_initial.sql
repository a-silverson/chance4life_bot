-- +goose Up

CREATE TABLE tuser (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    telegram_id  bigint UNIQUE,
    first_name  TEXT,
    last_name  TEXT,
    username  TEXT,
    profession  TEXT,
    full_name  TEXT,
    phone_number TEXT,
    status TEXT DEFAULT 'new',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_tuser_telegram_id ON tuser(telegram_id);

CREATE TABLE fsm_state (
    user_telegram_id bigint REFERENCES tuser(telegram_id) ON DELETE CASCADE,
    state_key TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE driver_license (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES tuser(id) ON DELETE CASCADE,
    image BYTEA,
    license_number TEXT,
    license_type TEXT,
    issue_date DATE,
    expiration_date DATE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_screen_shot (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES tuser(id) ON DELETE CASCADE,
    image BYTEA,
    company TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS support_topic (
    id INTEGER PRIMARY KEY,
    user_id UUID REFERENCES tuser(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
);


CREATE TABLE IF NOT EXISTS support_message (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    topic_id INTEGER REFERENCES support_topic(id) ON DELETE CASCADE,
    user_id UUID REFERENCES tuser(id) ON DELETE CASCADE,
    message TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);


CREATE INDEX idx_fsm_state_user_telegram_id ON fsm_state using hash (user_telegram_id);

-- +goose Down
DROP TABLE app_screen_shot;
DROP TABLE driver_license;
DROP INDEX idx_fsm_state_user_telegram_id;
DROP INDEX idx_tuser_telegram_id;
DROP TABLE fsm_state;
DROP TABLE tuser;


