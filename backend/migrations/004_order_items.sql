CREATE TABLE IF NOT EXISTS order_items (
    id           SERIAL PRIMARY KEY,
    order_id     INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    perfume_id   INTEGER REFERENCES perfumes(id) ON DELETE SET NULL,
    quantity     INTEGER NOT NULL,
    amount_cents INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS order_items_order_id_idx ON order_items(order_id);

ALTER TABLE orders DROP COLUMN IF EXISTS perfume_id;
