CREATE TABLE jobs (
    id INTEGER PRIMARY KEY,
    document_id INTEGER NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('slice', 'replies')),
    state TEXT NOT NULL CHECK (state IN ('queued', 'starting', 'prompted', 'finished', 'closed', 'lost', 'skipped')),
    queued_at TEXT NOT NULL,
    pane TEXT,             -- herdr's pane id
    line TEXT,             -- the line sent to the pane
    prompt_seq INTEGER,    -- the agent's completion_seq when the line was sent
    blocked_at TEXT,
    ended_at TEXT,
    closed_at TEXT,
    note TEXT
) STRICT;

-- One pane at work per document; one queued job per document and kind, so comments sent again fold into it.
CREATE UNIQUE INDEX jobs_at_work ON jobs (document_id) WHERE state IN ('starting', 'prompted');
CREATE UNIQUE INDEX jobs_queued ON jobs (document_id, kind) WHERE state = 'queued';
CREATE INDEX jobs_by_state ON jobs (state, id);
