
-- +goose Up

CREATE TABLE subscriptions (
    id UUID PRIMARY KEY,

    url TEXT NOT NULL
        CHECK (BTRIM(url) <> ''),

    event_types TEXT[] NOT NULL
        CHECK (
            CARDINALITY(event_types) > 0
            AND ARRAY_POSITION(event_types, NULL) IS NULL
        ),

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_subscriptions_event_types
ON subscriptions USING GIN(event_types);


-- +goose Down

DROP TABLE subscriptions;
