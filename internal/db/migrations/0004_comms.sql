CREATE TABLE frequencies (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    label         TEXT    NOT NULL,
    frequency_mhz TEXT    NOT NULL DEFAULT '',
    mode          TEXT    NOT NULL DEFAULT '',
    tone          TEXT    NOT NULL DEFAULT '',
    notes         TEXT    NOT NULL DEFAULT '',
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL
);

CREATE TABLE contacts (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    name                TEXT    NOT NULL,
    callsign            TEXT    NOT NULL DEFAULT '',
    preferred_frequency TEXT    NOT NULL DEFAULT '',
    phone               TEXT    NOT NULL DEFAULT '',
    notes               TEXT    NOT NULL DEFAULT '',
    created_at          TEXT    NOT NULL,
    updated_at          TEXT    NOT NULL
);

CREATE TABLE net_schedules (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    name          TEXT    NOT NULL,
    frequency_ref TEXT    NOT NULL DEFAULT '',
    day_time      TEXT    NOT NULL DEFAULT '',
    notes         TEXT    NOT NULL DEFAULT '',
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL
);

CREATE TABLE message_log (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    logged_at     TEXT    NOT NULL,
    from_party    TEXT    NOT NULL DEFAULT '',
    to_party      TEXT    NOT NULL DEFAULT '',
    frequency_ref TEXT    NOT NULL DEFAULT '',
    summary       TEXT    NOT NULL DEFAULT '',
    notes         TEXT    NOT NULL DEFAULT '',
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL
);
CREATE INDEX idx_message_log_logged_at ON message_log (logged_at);

CREATE TABLE signal_reports (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    logged_at     TEXT    NOT NULL,
    contact       TEXT    NOT NULL DEFAULT '',
    frequency_ref TEXT    NOT NULL DEFAULT '',
    report        TEXT    NOT NULL DEFAULT '',
    notes         TEXT    NOT NULL DEFAULT '',
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL
);
CREATE INDEX idx_signal_reports_logged_at ON signal_reports (logged_at);
