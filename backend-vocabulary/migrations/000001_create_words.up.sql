CREATE TABLE words (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    en         VARCHAR(100) NOT NULL CHECK (btrim(en) <> ''),
    ru         VARCHAR(100) NOT NULL CHECK (btrim(ru) <> ''),
    info       TEXT         NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX words_created_at_idx ON words (created_at);