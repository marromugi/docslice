ALTER TABLE documents ADD COLUMN file TEXT;
ALTER TABLE documents ADD COLUMN sha256 TEXT;
CREATE UNIQUE INDEX documents_sha256 ON documents (sha256);
