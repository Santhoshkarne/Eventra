
-- +goose Up

CREATE TABLE events (
    id UUID PRIMARY KEY,

    event_type TEXT NOT NULL
        CHECK (BTRIM(event_type) <> ''),

    payload JSONB NOT NULL
        CHECK (JSONB_TYPEOF(payload) = 'object'),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_events_event_type
ON events(event_type);

CREATE INDEX idx_events_created_at
ON events(created_at);


-- +goose Down

DROP TABLE events;
