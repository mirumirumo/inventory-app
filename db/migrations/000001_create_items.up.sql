CREATE TABLE IF NOT EXISTS items (
    id         SERIAL       PRIMARY KEY,
    name       VARCHAR(200) NOT NULL,
    sku        VARCHAR(100) NOT NULL UNIQUE,
    quantity   INT          NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    location   VARCHAR(200) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
