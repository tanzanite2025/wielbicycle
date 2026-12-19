-- Canonicalize known legacy role values before enforcing the role domain.
UPDATE users
SET role = lower(role)
WHERE role IS NOT NULL
  AND lower(role) IN ('admin', 'manager', 'editor', 'support', 'viewer', 'user', 'test_user');

UPDATE users
SET role = 'admin'
WHERE role IS NOT NULL
  AND lower(role) = 'administrator';

UPDATE users
SET role = 'manager'
WHERE role IS NOT NULL
  AND lower(role) = 'shop_manager';

UPDATE users
SET role = 'support'
WHERE role IS NOT NULL
  AND lower(role) IN ('agent', 'customer_service');

UPDATE users
SET role = 'user'
WHERE role IS NOT NULL
  AND lower(role) = 'subscriber';

DO $$
DECLARE
    invalid_role_count BIGINT;
BEGIN
    SELECT COUNT(*)
    INTO invalid_role_count
    FROM users
    WHERE role IS NULL
       OR role NOT IN ('admin', 'manager', 'editor', 'support', 'viewer', 'user', 'test_user');

    IF invalid_role_count > 0 THEN
        RAISE EXCEPTION 'users.role contains % unsupported value(s)', invalid_role_count;
    END IF;
END $$;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS auth_version BIGINT NOT NULL DEFAULT 0;

ALTER TABLE users
    ADD CONSTRAINT users_role_allowed
    CHECK (role IN ('admin', 'manager', 'editor', 'support', 'viewer', 'user', 'test_user'));

CREATE TABLE IF NOT EXISTS auth_refresh_token_sessions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_id VARCHAR(128) NOT NULL,
    token_hash VARCHAR(128) NOT NULL,
    audience VARCHAR(32) NOT NULL,
    issued_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    replaced_by_token_id VARCHAR(128),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT auth_refresh_token_audience_allowed
        CHECK (audience IN ('admin', 'storefront')),
    CONSTRAINT auth_refresh_token_consumed_or_revoked_at_check
        CHECK (consumed_at IS NULL OR revoked_at IS NULL)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_auth_refresh_token_sessions_token_id
    ON auth_refresh_token_sessions(token_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_auth_refresh_token_sessions_token_hash
    ON auth_refresh_token_sessions(token_hash);
CREATE INDEX IF NOT EXISTS idx_auth_refresh_token_sessions_user_id
    ON auth_refresh_token_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_auth_refresh_token_sessions_expiry
    ON auth_refresh_token_sessions(expires_at);
