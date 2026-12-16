-- A document's name is one per folder, whatever the content; documents recorded before may break it.
DROP INDEX documents_sha256;
-- The highest id a deleted document had: no later document takes it, so an open page never reaches another document.
CREATE TABLE deleted_documents (last_id INTEGER NOT NULL) STRICT;
INSERT INTO deleted_documents (last_id) VALUES (0);
