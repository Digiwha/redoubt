CREATE TABLE settings (
    id             INTEGER PRIMARY KEY CHECK (id = 1),
    household_size INTEGER NOT NULL DEFAULT 1,
    units          TEXT    NOT NULL DEFAULT 'imperial',
    location_label TEXT    NOT NULL DEFAULT '',
    updated_at     TEXT    NOT NULL
);
