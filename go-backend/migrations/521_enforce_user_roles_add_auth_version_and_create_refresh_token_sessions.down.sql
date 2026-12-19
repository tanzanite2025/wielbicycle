DROP TABLE IF EXISTS auth_refresh_token_sessions;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_role_allowed;

ALTER TABLE users
    DROP COLUMN IF EXISTS auth_version;
