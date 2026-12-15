CREATE TABLE IF NOT EXISTS ops_domain_bindings (
    id BIGSERIAL PRIMARY KEY,
    domain VARCHAR(255) NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT 'alias',
    environment VARCHAR(32) NOT NULL DEFAULT 'production',
    provider VARCHAR(32) NOT NULL DEFAULT 'cloudflare',
    zone VARCHAR(255) NOT NULL DEFAULT '',
    target VARCHAR(255) NOT NULL DEFAULT '',
    proxy_mode VARCHAR(32) NOT NULL DEFAULT 'unknown',
    tls_mode VARCHAR(32) NOT NULL DEFAULT 'unknown',
    redirect_target VARCHAR(255) NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ops_domain_binding_domain
    ON ops_domain_bindings (domain);
CREATE INDEX IF NOT EXISTS idx_ops_domain_binding_role
    ON ops_domain_bindings (role);
CREATE INDEX IF NOT EXISTS idx_ops_domain_binding_environment
    ON ops_domain_bindings (environment);
CREATE INDEX IF NOT EXISTS idx_ops_domain_binding_status
    ON ops_domain_bindings (status);

INSERT INTO ops_domain_bindings (
    domain,
    role,
    environment,
    provider,
    zone,
    target,
    proxy_mode,
    tls_mode,
    status,
    enabled,
    notes
)
VALUES
    (
        'wielbicycle.com',
        'canonical',
        'production',
        'cloudflare',
        'wielbicycle.com',
        'wielbicycle-web:8080',
        'proxied',
        'full_strict',
        'active',
        TRUE,
        'Wielbicycle production canonical domain.'
    ),
    (
        'www.wielbicycle.com',
        'alias',
        'production',
        'cloudflare',
        'wielbicycle.com',
        'wielbicycle-web:8080',
        'proxied',
        'full_strict',
        'active',
        TRUE,
        'Wielbicycle production www alias.'
    ),
    (
        'admin.wielbicycle.com',
        'admin',
        'production',
        'cloudflare',
        'wielbicycle.com',
        'wielbicycle-web:8080',
        'proxied',
        'full_strict',
        'active',
        TRUE,
        'Wielbicycle admin entry domain; shares the web gateway with the storefront.'
    )
ON CONFLICT (domain) DO NOTHING;
