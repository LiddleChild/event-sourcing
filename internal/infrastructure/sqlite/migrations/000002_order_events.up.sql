CREATE TABLE order_events (
    id           TEXT PRIMARY KEY NOT NULL,
    order_id     TEXT NOT NULL,
    version      INTEGER NOT NULL,
    event_name   TEXT NOT NULL,
    data         TEXT NOT NULL,
    occurred_at  TEXT NOT NULL,
    recorded_at  TEXT NOT NULL,

    CONSTRAINT uq_order_events_order_version
        UNIQUE (order_id, version)
);

CREATE INDEX idx_order_events_order_id
    ON order_events (order_id);
