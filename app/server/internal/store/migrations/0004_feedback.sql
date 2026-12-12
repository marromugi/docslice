CREATE TABLE feedback_sends (
    id INTEGER PRIMARY KEY,
    document_id INTEGER NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    n INTEGER NOT NULL CHECK (n >= 1), -- the document's sends, counted from 1
    at TEXT NOT NULL,
    file TEXT NOT NULL,                -- the file written, relative to WORK, '/'-separated
    UNIQUE (document_id, n)
) STRICT;

CREATE TABLE feedback_replies (
    id INTEGER PRIMARY KEY,
    document_id INTEGER NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    target TEXT NOT NULL,  -- what the reply is on; the draft holds one reply per target
    reply TEXT NOT NULL,   -- one element of the list `docslice answer --from` reads, as JSON
    updated_at TEXT NOT NULL,
    send_id INTEGER REFERENCES feedback_sends (id) ON DELETE CASCADE -- NULL while in the draft
) STRICT;

CREATE UNIQUE INDEX feedback_draft_targets ON feedback_replies (document_id, target) WHERE send_id IS NULL;
CREATE INDEX feedback_replies_by_document ON feedback_replies (document_id, id);
