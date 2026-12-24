-- Tidying writes a clean copy first, and the person reviews its pages. The tidyings before this proposed changes to
-- answer first: none of them can be carried on, so all are given up. Their proposals stay in tidy_proposals, unread.
ALTER TABLE tidies ADD COLUMN model TEXT NOT NULL DEFAULT 'haiku';
UPDATE tidies SET dropped_at = coalesce(finished_at, answered_at, proposed_at, started_at) WHERE dropped_at IS NULL;

-- One page the clean copy changed.
CREATE TABLE tidy_pages (
    tidy_id INTEGER NOT NULL REFERENCES tidies (id) ON DELETE CASCADE,
    n INTEGER NOT NULL,
    document_id INTEGER NOT NULL, -- no reference: the page stays when its document is deleted
    page INTEGER NOT NULL,
    told TEXT NOT NULL,           -- JSON: what changed, where to look, and what the comparison found
    answer TEXT,                  -- JSON
    result TEXT CHECK (result IN ('made', 'undone')),
    said TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (tidy_id, n)
) STRICT;
