ALTER TABLE words
    ADD COLUMN level VARCHAR(2) NOT NULL DEFAULT ''
    CHECK (level IN ('', 'A1', 'A2', 'B1', 'B2', 'C1', 'C2'));