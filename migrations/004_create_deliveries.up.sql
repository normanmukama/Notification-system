CREATE TABLE deliveries (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id                UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    webhook_id              UUID NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
    attempt                 INT NOT NULL DEFAULT 1,
    status                  TEXT NOT NULL,
    request_headers         JSONB,
    request_body            JSONB NOT NULL,
    response_status_code    INT,
    response_headers        JSONB,
    response_body           TEXT,
    error_message           TEXT,
    duration_ms             INT,
    next_retry_at           TIMESTAMPTZ,
    delivered_at            TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT deliveries_status_check CHECK (
        status IN ('pending', 'success', 'failed', 'retrying')
    ),
    CONSTRAINT deliveries_attempt_positive CHECK (attempt > 0)
);

-- Indexes
CREATE INDEX idx_deliveries_event_id ON deliveries (event_id);
CREATE INDEX idx_deliveries_webhook_id ON deliveries (webhook_id);
CREATE INDEX idx_deliveries_status ON deliveries (status);
CREATE INDEX idx_deliveries_next_retry_at ON deliveries (next_retry_at)
    WHERE status = 'retrying' AND next_retry_at IS NOT NULL;
CREATE INDEX idx_deliveries_created_at ON deliveries (created_at DESC);
CREATE INDEX idx_deliveries_retry_query ON deliveries (status, next_retry_at)
    WHERE status = 'retrying';

-- Trigger
CREATE TRIGGER update_deliveries_updated_at
    BEFORE UPDATE ON deliveries
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
