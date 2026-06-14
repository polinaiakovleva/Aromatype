CREATE TABLE IF NOT EXISTS perfumes (
    id           SERIAL PRIMARY KEY,
    name         TEXT NOT NULL,
    brand        TEXT NOT NULL,
    image_url    TEXT,
    description  TEXT,
    gender       TEXT,
    price        INTEGER,
    accords      TEXT[],
    notes_top    TEXT[],
    notes_middle TEXT[],
    notes_base   TEXT[]
);

CREATE TABLE IF NOT EXISTS users (
    id          SERIAL PRIMARY KEY,
    telegram_id BIGINT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS cart_items (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    perfume_id INTEGER NOT NULL REFERENCES perfumes(id) ON DELETE CASCADE,
    quantity   INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    PRIMARY KEY (user_id, perfume_id)
);

CREATE TABLE IF NOT EXISTS favorites (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    perfume_id INTEGER NOT NULL REFERENCES perfumes(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, perfume_id)
);
