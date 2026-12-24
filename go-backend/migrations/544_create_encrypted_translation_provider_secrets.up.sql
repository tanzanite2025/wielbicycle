CREATE TABLE IF NOT EXISTS translation_provider_secrets (
    secret_reference VARCHAR(255) PRIMARY KEY,
    encrypted_value TEXT NOT NULL CHECK (encrypted_value <> ''),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
