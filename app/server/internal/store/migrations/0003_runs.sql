CREATE TABLE runs (
    id INTEGER PRIMARY KEY,
    document_id INTEGER NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    run TEXT NOT NULL,
    cmd TEXT NOT NULL,
    first_at TEXT NOT NULL, -- at of the run's earliest line read
    last_at TEXT NOT NULL,  -- at of its latest line read
    start TEXT,             -- the start line's own fields but pages, a JSON object; NULL until it is read
    pages TEXT,             -- the pages the start line named, a JSON array of integers; NULL when it had no pages
    outcome TEXT CHECK (outcome IN ('done', 'failed')),
    ended_at TEXT,
    done TEXT,              -- the done line's own fields, a JSON object
    error TEXT,             -- the failed line's error
    UNIQUE (document_id, run),
    CHECK ((outcome IS NULL) = (ended_at IS NULL))
) STRICT;

CREATE INDEX runs_by_time ON runs (document_id, first_at);

CREATE TABLE run_pages (
    run_id INTEGER NOT NULL REFERENCES runs (id) ON DELETE CASCADE,
    page INTEGER NOT NULL,
    at TEXT NOT NULL,
    facts TEXT NOT NULL, -- the page line's own fields but page, a JSON object
    PRIMARY KEY (run_id, page)
) STRICT;

CREATE TABLE event_files (
    document_id INTEGER PRIMARY KEY REFERENCES documents (id) ON DELETE CASCADE,
    read_to INTEGER NOT NULL, -- bytes of WORK/events.jsonl read in, up to the end of a whole line
    head TEXT NOT NULL,       -- SHA-256 of the file's first line, hex; '' before a whole line is read
    skipped INTEGER NOT NULL  -- lines up to read_to that were not read in
) STRICT;
