CREATE TABLE firearms (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    name           TEXT    NOT NULL,
    make           TEXT    NOT NULL DEFAULT '',
    model          TEXT    NOT NULL DEFAULT '',
    caliber        TEXT    NOT NULL DEFAULT '',
    serial_number  TEXT    NOT NULL DEFAULT '',
    acquired_date  TEXT,
    round_count    INTEGER NOT NULL DEFAULT 0,
    location       TEXT    NOT NULL DEFAULT '',
    notes          TEXT    NOT NULL DEFAULT '',
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL
);

CREATE TABLE ammunition (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    caliber        TEXT    NOT NULL,
    quantity       INTEGER NOT NULL DEFAULT 0,
    type           TEXT    NOT NULL DEFAULT '',
    acquired_date  TEXT,
    location       TEXT    NOT NULL DEFAULT '',
    notes          TEXT    NOT NULL DEFAULT '',
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL
);
CREATE INDEX idx_ammunition_caliber ON ammunition (caliber);

CREATE TABLE magazines (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    caliber        TEXT    NOT NULL DEFAULT '',
    capacity       INTEGER NOT NULL DEFAULT 0,
    quantity       INTEGER NOT NULL DEFAULT 1,
    condition      TEXT    NOT NULL DEFAULT '',
    notes          TEXT    NOT NULL DEFAULT '',
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL
);

CREATE TABLE maintenance_log (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    firearm_id     INTEGER NOT NULL REFERENCES firearms(id) ON DELETE CASCADE,
    performed_at   TEXT    NOT NULL,
    description    TEXT    NOT NULL DEFAULT '',
    rounds_fired   INTEGER NOT NULL DEFAULT 0,
    notes          TEXT    NOT NULL DEFAULT '',
    created_at     TEXT    NOT NULL,
    updated_at     TEXT    NOT NULL
);
CREATE INDEX idx_maintenance_log_firearm_id ON maintenance_log (firearm_id);
