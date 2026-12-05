CREATE TABLE inventory_projections (
    product_id TEXT PRIMARY KEY NOT NULL,
    on_hand    INTEGER NOT NULL,
    reserved   INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    version    INTEGER NOT NULL,

    FOREIGN KEY (product_id) REFERENCES products (id)
);
