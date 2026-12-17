-- Whether a person marked the document reviewed on the screen. Sending comments on it takes the mark off.
ALTER TABLE documents ADD COLUMN reviewed INTEGER NOT NULL DEFAULT 0 CHECK (reviewed IN (0, 1));
