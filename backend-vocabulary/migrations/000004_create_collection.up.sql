CREATE TABLE collections (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(100) NOT NULL CHECK (btrim(name) <> ''),
    kind       VARCHAR(10)  NOT NULL DEFAULT 'other' CHECK (kind IN ('movie', 'series', 'book', 'game', 'other')),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX collections_name_lower_idx ON collections (lower(name));

ALTER TABLE words
    ADD COLUMN collection_id UUID REFERENCES collections (id) ON DELETE SET NULL;

CREATE INDEX words_collection_id_idx ON words (collection_id);