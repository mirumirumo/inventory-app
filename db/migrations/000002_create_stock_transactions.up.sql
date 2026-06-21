CREATE TABLE IF NOT EXISTS stock_transactions (
    id         SERIAL      PRIMARY KEY,
    item_id    INT         NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    type       VARCHAR(10) NOT NULL CHECK (type IN ('IN', 'OUT')),
    quantity   INT         NOT NULL CHECK (quantity > 0),
    note       TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stock_transactions_item_id ON stock_transactions(item_id);
