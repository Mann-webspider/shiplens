CREATE TABLE events (
    id          TEXT    PRIMARY KEY,
    source      TEXT    NOT NULL,
    source_id   TEXT    NOT NULL,
    type        TEXT    NOT NULL,
    project_id  TEXT    NOT NULL,
    environment TEXT    NOT NULL,
    occurred_at INTEGER NOT NULL,
    ingested_at INTEGER NOT NULL,
    actor       TEXT    NOT NULL,
    commit_sha  TEXT    NOT NULL,
    version     TEXT    NOT NULL,
    status      TEXT    NOT NULL,
    duration_ms INTEGER NOT NULL,
    attributes  TEXT    NOT NULL,
    raw_ref     TEXT    NOT NULL
);

CREATE INDEX events_project_occurred_at ON events (project_id, occurred_at);
