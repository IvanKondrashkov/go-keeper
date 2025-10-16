CREATE TABLE IF NOT EXISTS data_records (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type INTEGER NOT NULL,
    encrypted_data BYTEA NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE,
    version INTEGER DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_data_records_id_user_id ON data_records(id, user_id);

ALTER TABLE data_records ADD CONSTRAINT data_records_id_user_id_unique UNIQUE (id, user_id);