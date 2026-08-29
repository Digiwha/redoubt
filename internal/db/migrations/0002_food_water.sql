CREATE TABLE food_items (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    name              TEXT    NOT NULL,
    category          TEXT    NOT NULL DEFAULT '',
    quantity          REAL    NOT NULL DEFAULT 0,
    unit              TEXT    NOT NULL DEFAULT '',
    calories_per_unit REAL    NOT NULL DEFAULT 0,
    expires_at        TEXT,
    location          TEXT    NOT NULL DEFAULT '',
    notes             TEXT    NOT NULL DEFAULT '',
    created_at        TEXT    NOT NULL,
    updated_at        TEXT    NOT NULL
);

CREATE INDEX idx_food_items_expires_at ON food_items (expires_at);

CREATE TABLE water_items (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    name                TEXT    NOT NULL,
    gallons             REAL    NOT NULL DEFAULT 0,
    purification_method TEXT    NOT NULL DEFAULT '',
    expires_at          TEXT,
    location            TEXT    NOT NULL DEFAULT '',
    notes               TEXT    NOT NULL DEFAULT '',
    created_at          TEXT    NOT NULL,
    updated_at          TEXT    NOT NULL
);

CREATE INDEX idx_water_items_expires_at ON water_items (expires_at);
