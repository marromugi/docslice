-- One tidying of the form of documents: those of a folder, or one alone. What is proposed waits here for the person's answer.
CREATE TABLE tidies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    folder TEXT NOT NULL,       -- the folder it was started for; empty when it was one document
    wish TEXT NOT NULL,         -- what the person asked of this one alone
    noticed TEXT NOT NULL,      -- JSON: what looked wrong in the content, which tidying leaves
    started_at TEXT NOT NULL,
    proposed_at TEXT,
    answered_at TEXT,
    finished_at TEXT,
    dropped_at TEXT
) STRICT;

CREATE TABLE tidy_documents (
    tidy_id INTEGER NOT NULL REFERENCES tidies (id) ON DELETE CASCADE,
    document_id INTEGER NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    PRIMARY KEY (tidy_id, document_id)
) STRICT;

CREATE INDEX tidy_documents_by_document ON tidy_documents (document_id);

CREATE TABLE tidy_proposals (
    tidy_id INTEGER NOT NULL REFERENCES tidies (id) ON DELETE CASCADE,
    n INTEGER NOT NULL,
    proposal TEXT NOT NULL,     -- JSON
    answer TEXT,                -- JSON
    result TEXT CHECK (result IN ('made', 'undone')),
    said TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (tidy_id, n)
) STRICT;
