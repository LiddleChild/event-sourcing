CREATE TABLE events (
    id            TEXT PRIMARY KEY NOT NULL,
    aggregate_type TEXT NOT NULL,
    aggregate_id  TEXT NOT NULL,
    version       INTEGER NOT NULL,
    event_name    TEXT NOT NULL,
    data          TEXT NOT NULL,
    occurred_at   TEXT NOT NULL,
    recorded_at   TEXT NOT NULL,

    CONSTRAINT uq_events_aggregate_version
        UNIQUE (aggregate_type, aggregate_id, version)
);

CREATE INDEX idx_events_aggregate
    ON events (aggregate_type, aggregate_id);
