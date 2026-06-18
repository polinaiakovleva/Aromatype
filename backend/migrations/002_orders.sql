CREATE TABLE IF NOT EXISTS orders (
    id           SERIAL PRIMARY KEY,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    perfume_id   INTEGER REFERENCES perfumes(id) ON DELETE SET NULL,
    status       TEXT NOT NULL DEFAULT 'pending',
                 -- pending | paid | failed | refunded
    amount_cents INTEGER NOT NULL,
    currency     TEXT NOT NULL DEFAULT 'RUB',
    provider     TEXT,
                 -- 'stripe' | 'yookassa' — NULL until payment provider is chosen
    provider_ref TEXT UNIQUE,
                 -- payment intent or order ID from the provider
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS orders_user_id_idx ON orders(user_id);
CREATE INDEX IF NOT EXISTS orders_status_idx  ON orders(status);
