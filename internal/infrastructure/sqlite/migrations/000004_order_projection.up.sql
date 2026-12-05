CREATE TABLE order_projections (
    id           TEXT PRIMARY KEY NOT NULL,
    status       TEXT NOT NULL,
    items        TEXT NOT NULL,
    created_at   TEXT NOT NULL,
    completed_at TEXT,
    cancelled_at TEXT,
    version      INTEGER NOT NULL
);
