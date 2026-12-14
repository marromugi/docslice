CREATE TABLE documents (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    work TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL
) STRICT;
