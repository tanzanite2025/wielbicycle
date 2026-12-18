CREATE TABLE IF NOT EXISTS download_documents (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(240) NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    category VARCHAR(80) NOT NULL,
    locale VARCHAR(20) NOT NULL DEFAULT 'en',
    version VARCHAR(80) NOT NULL DEFAULT '',
    applicable_scope TEXT NOT NULL DEFAULT '',
    file_asset_id BIGINT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    sort_order INTEGER NOT NULL DEFAULT 0,
    published_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS download_documents_public_lookup_idx
    ON download_documents (locale, status, category, sort_order, id);

CREATE INDEX IF NOT EXISTS download_documents_file_asset_idx
    ON download_documents (file_asset_id);

CREATE INDEX IF NOT EXISTS download_documents_deleted_at_idx
    ON download_documents (deleted_at);
