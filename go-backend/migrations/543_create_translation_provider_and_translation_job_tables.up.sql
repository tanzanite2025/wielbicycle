CREATE TABLE IF NOT EXISTS translation_provider_configs (
    id BIGSERIAL PRIMARY KEY,
    provider_code VARCHAR(100) NOT NULL,
    display_name VARCHAR(160) NOT NULL,
    base_url TEXT NOT NULL,
    priority INTEGER NOT NULL DEFAULT 100,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    supported_source_locales JSONB NOT NULL DEFAULT '[]'::jsonb,
    supported_target_locales JSONB NOT NULL DEFAULT '[]'::jsonb,
    timeout_seconds INTEGER NOT NULL DEFAULT 60,
    daily_character_limit BIGINT,
    monthly_cost_limit NUMERIC(20, 6),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_translation_provider_configs_provider_code UNIQUE (provider_code),
    CONSTRAINT chk_translation_provider_configs_priority_nonnegative CHECK (priority >= 0),
    CONSTRAINT chk_translation_provider_configs_timeout_positive CHECK (timeout_seconds > 0),
    CONSTRAINT chk_translation_provider_configs_daily_limit_nonnegative CHECK (daily_character_limit IS NULL OR daily_character_limit >= 0),
    CONSTRAINT chk_translation_provider_configs_monthly_cost_nonnegative CHECK (monthly_cost_limit IS NULL OR monthly_cost_limit >= 0),
    CONSTRAINT chk_translation_provider_configs_source_locales_array CHECK (jsonb_typeof(supported_source_locales) = 'array'),
    CONSTRAINT chk_translation_provider_configs_target_locales_array CHECK (jsonb_typeof(supported_target_locales) = 'array')
);

CREATE INDEX IF NOT EXISTS idx_translation_provider_configs_enabled_priority
    ON translation_provider_configs(enabled, priority);

CREATE TABLE IF NOT EXISTS translation_provider_credentials (
    id BIGSERIAL PRIMARY KEY,
    provider_configuration_id BIGINT NOT NULL REFERENCES translation_provider_configs(id) ON DELETE CASCADE,
    secret_reference VARCHAR(255) NOT NULL,
    priority INTEGER NOT NULL DEFAULT 100,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    cooldown_until TIMESTAMPTZ,
    last_success_at TIMESTAMPTZ,
    last_failure_at TIMESTAMPTZ,
    failure_count INTEGER NOT NULL DEFAULT 0,
    usage_window_started_at TIMESTAMPTZ,
    used_characters BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_translation_provider_credentials_reference UNIQUE (provider_configuration_id, secret_reference),
    CONSTRAINT chk_translation_provider_credentials_priority_nonnegative CHECK (priority >= 0),
    CONSTRAINT chk_translation_provider_credentials_failure_count_nonnegative CHECK (failure_count >= 0),
    CONSTRAINT chk_translation_provider_credentials_used_characters_nonnegative CHECK (used_characters >= 0)
);

CREATE INDEX IF NOT EXISTS idx_translation_provider_credentials_route
    ON translation_provider_credentials(provider_configuration_id, enabled, priority, cooldown_until);

CREATE TABLE IF NOT EXISTS translation_jobs (
    id BIGSERIAL PRIMARY KEY,
    idempotency_key VARCHAR(255) NOT NULL,
    resource_type VARCHAR(80) NOT NULL,
    resource_id BIGINT NOT NULL,
    source_locale VARCHAR(20) NOT NULL,
    target_locales JSONB NOT NULL DEFAULT '[]'::jsonb,
    translation_mode VARCHAR(40) NOT NULL DEFAULT 'missing_only',
    status VARCHAR(40) NOT NULL DEFAULT 'draft',
    requested_by_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    total_items INTEGER NOT NULL DEFAULT 0,
    completed_items INTEGER NOT NULL DEFAULT 0,
    failed_items INTEGER NOT NULL DEFAULT 0,
    provider_policy VARCHAR(80) NOT NULL DEFAULT 'primary_with_fallback',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    CONSTRAINT uq_translation_jobs_idempotency_key UNIQUE (idempotency_key),
    CONSTRAINT chk_translation_jobs_resource_type_allowed CHECK (resource_type IN (
        'product',
        'post',
        'faq',
        'product_category',
        'policy',
        'customer_service_message',
        'notification_template',
        'storefront_message_file'
    )),
    CONSTRAINT chk_translation_jobs_resource_id_positive CHECK (resource_id > 0),
    CONSTRAINT chk_translation_jobs_source_locale_nonempty CHECK (BTRIM(source_locale) <> ''),
    CONSTRAINT chk_translation_jobs_target_locales_array CHECK (jsonb_typeof(target_locales) = 'array'),
    CONSTRAINT chk_translation_jobs_translation_mode_allowed CHECK (translation_mode IN ('missing_only', 'replace_existing')),
    CONSTRAINT chk_translation_jobs_status_allowed CHECK (status IN ('draft', 'queued', 'running', 'review_required', 'published', 'failed', 'cancelled')),
    CONSTRAINT chk_translation_jobs_item_counts_nonnegative CHECK (
        total_items >= 0 AND completed_items >= 0 AND failed_items >= 0
    )
);

CREATE INDEX IF NOT EXISTS idx_translation_jobs_resource
    ON translation_jobs(resource_type, resource_id, source_locale);
CREATE INDEX IF NOT EXISTS idx_translation_jobs_status_created_at
    ON translation_jobs(status, created_at);

CREATE TABLE IF NOT EXISTS translation_job_items (
    id BIGSERIAL PRIMARY KEY,
    translation_job_id BIGINT NOT NULL REFERENCES translation_jobs(id) ON DELETE CASCADE,
    idempotency_key VARCHAR(255) NOT NULL,
    resource_type VARCHAR(80) NOT NULL,
    resource_id BIGINT NOT NULL,
    field_path VARCHAR(255) NOT NULL,
    source_locale VARCHAR(20) NOT NULL,
    target_locale VARCHAR(20) NOT NULL,
    source_text TEXT NOT NULL,
    translated_text TEXT NOT NULL DEFAULT '',
    status VARCHAR(40) NOT NULL DEFAULT 'queued',
    provider_configuration_id BIGINT REFERENCES translation_provider_configs(id) ON DELETE SET NULL,
    provider_credential_id BIGINT REFERENCES translation_provider_credentials(id) ON DELETE SET NULL,
    provider_model VARCHAR(160) NOT NULL DEFAULT '',
    attempt_count INTEGER NOT NULL DEFAULT 0,
    validation_errors JSONB NOT NULL DEFAULT '[]'::jsonb,
    reviewed_by_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_translation_job_items_idempotency_key UNIQUE (idempotency_key),
    CONSTRAINT chk_translation_job_items_resource_type_allowed CHECK (resource_type IN (
        'product',
        'post',
        'faq',
        'product_category',
        'policy',
        'customer_service_message',
        'notification_template',
        'storefront_message_file'
    )),
    CONSTRAINT chk_translation_job_items_resource_id_positive CHECK (resource_id > 0),
    CONSTRAINT chk_translation_job_items_field_path_nonempty CHECK (BTRIM(field_path) <> ''),
    CONSTRAINT chk_translation_job_items_source_locale_nonempty CHECK (BTRIM(source_locale) <> ''),
    CONSTRAINT chk_translation_job_items_target_locale_nonempty CHECK (BTRIM(target_locale) <> ''),
    CONSTRAINT chk_translation_job_items_status_allowed CHECK (status IN (
        'queued',
        'running',
        'review_required',
        'validation_failed',
        'failed_retryable',
        'failed_terminal',
        'published',
        'cancelled'
    )),
    CONSTRAINT chk_translation_job_items_attempt_count_nonnegative CHECK (attempt_count >= 0),
    CONSTRAINT chk_translation_job_items_validation_errors_array CHECK (jsonb_typeof(validation_errors) = 'array')
);

CREATE INDEX IF NOT EXISTS idx_translation_job_items_job_id_status
    ON translation_job_items(translation_job_id, status);
CREATE INDEX IF NOT EXISTS idx_translation_job_items_resource_field_locale
    ON translation_job_items(resource_type, resource_id, field_path, target_locale);

CREATE TABLE IF NOT EXISTS translation_glossary_terms (
    id BIGSERIAL PRIMARY KEY,
    source_locale VARCHAR(20) NOT NULL,
    source_term TEXT NOT NULL,
    target_locale VARCHAR(20) NOT NULL,
    target_term TEXT NOT NULL,
    term_type VARCHAR(40) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_translation_glossary_terms_locale_and_source UNIQUE (source_locale, source_term, target_locale),
    CONSTRAINT chk_translation_glossary_terms_source_locale_nonempty CHECK (BTRIM(source_locale) <> ''),
    CONSTRAINT chk_translation_glossary_terms_target_locale_nonempty CHECK (BTRIM(target_locale) <> ''),
    CONSTRAINT chk_translation_glossary_terms_source_term_nonempty CHECK (BTRIM(source_term) <> ''),
    CONSTRAINT chk_translation_glossary_terms_target_term_nonempty CHECK (BTRIM(target_term) <> ''),
    CONSTRAINT chk_translation_glossary_terms_type_allowed CHECK (term_type IN ('brand', 'technical', 'do_not_translate', 'preferred_translation'))
);

CREATE INDEX IF NOT EXISTS idx_translation_glossary_terms_lookup
    ON translation_glossary_terms(source_locale, target_locale, enabled);
