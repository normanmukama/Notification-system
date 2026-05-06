-- Create updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create webhooks table
CREATE TABLE webhooks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    url             TEXT NOT NULL,
    event_types     TEXT[] NOT NULL,
    secret          TEXT,
    description     TEXT,
    retry_config    JSONB NOT NULL DEFAULT '{
        "max_attempts": 5,
        "initial_delay_seconds": 60,
        "backoff_multiplier": 2.0,
        "timeout_seconds": 30
    }'::jsonb,
    active          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ,

    CONSTRAINT webhooks_event_types_not_empty CHECK (array_length(event_types, 1) > 0),
    CONSTRAINT webhooks_url_https CHECK (url LIKE 'https://%')
);

-- Indexes
CREATE UNIQUE INDEX idx_webhooks_url_unique ON webhooks (url) WHERE deleted_at IS NULL;
CREATE INDEX idx_webhooks_event_types ON webhooks USING GIN (event_types);
CREATE INDEX idx_webhooks_active ON webhooks (active) WHERE deleted_at IS NULL;
CREATE INDEX idx_webhooks_deleted_at ON webhooks (deleted_at);

-- Trigger
CREATE TRIGGER update_webhooks_updated_at
    BEFORE UPDATE ON webhooks
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
