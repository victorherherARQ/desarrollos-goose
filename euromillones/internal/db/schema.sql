-- Euromillones schema (Go port).
-- One row per draw. Date is unique to make ingestion idempotent.

CREATE TABLE IF NOT EXISTS draws (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    date    TEXT    NOT NULL UNIQUE, -- ISO-8601 YYYY-MM-DD
    n1      INTEGER NOT NULL,
    n2      INTEGER NOT NULL,
    n3      INTEGER NOT NULL,
    n4      INTEGER NOT NULL,
    n5      INTEGER NOT NULL,
    s1      INTEGER NOT NULL,
    s2      INTEGER NOT NULL,
    source  TEXT    NOT NULL DEFAULT 'github:daowa89',
    loaded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_draws_date ON draws(date);
