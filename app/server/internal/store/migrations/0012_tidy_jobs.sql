-- A job is for a document or for a tidying, which spans several. SQLite changes no CHECK in place, so the table is
-- made anew.
CREATE TABLE jobs_new (
    id INTEGER PRIMARY KEY,
    document_id INTEGER REFERENCES documents (id) ON DELETE CASCADE,
    tidy_id INTEGER REFERENCES tidies (id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('slice', 'replies', 'tidy')),
    state TEXT NOT NULL CHECK (state IN ('queued', 'starting', 'prompted', 'finished', 'closed', 'lost', 'skipped')),
    queued_at TEXT NOT NULL,
    pane TEXT,             -- herdr's pane id
    line TEXT,             -- the line sent to the pane
    prompt_seq INTEGER,    -- the agent's completion_seq when the line was sent
    blocked_at TEXT,
    ended_at TEXT,
    closed_at TEXT,
    note TEXT,
    prompted_at TEXT,      -- when the line was sent; a run that ended after it is the line's
    CHECK ((kind = 'tidy') = (tidy_id IS NOT NULL)),
    CHECK ((kind = 'tidy') = (document_id IS NULL))
) STRICT;

INSERT INTO jobs_new (id, document_id, kind, state, queued_at, pane, line, prompt_seq, blocked_at, ended_at, closed_at, note, prompted_at)
SELECT id, document_id, kind, state, queued_at, pane, line, prompt_seq, blocked_at, ended_at, closed_at, note, prompted_at FROM jobs;
DROP TABLE jobs;
ALTER TABLE jobs_new RENAME TO jobs;

-- One pane at work per document and per tidying; one queued job per document and kind, and per tidying.
CREATE UNIQUE INDEX jobs_at_work ON jobs (document_id) WHERE state IN ('starting', 'prompted');
CREATE UNIQUE INDEX jobs_queued ON jobs (document_id, kind) WHERE state = 'queued';
CREATE UNIQUE INDEX jobs_tidy_at_work ON jobs (tidy_id) WHERE state IN ('starting', 'prompted');
CREATE UNIQUE INDEX jobs_tidy_queued ON jobs (tidy_id) WHERE state = 'queued';
CREATE INDEX jobs_by_state ON jobs (state, id);
