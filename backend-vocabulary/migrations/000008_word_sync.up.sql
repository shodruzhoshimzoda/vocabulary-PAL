BEGIN;

ALTER TABLE words
ADD COLUMN version BIGINT NOT NULL
DEFAULT 1 CHECK (version > 0);

CREATE FUNCTION pal_bump_word_version()
RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.version := OLD.version + 1;
    NEW.updated_at := clock_timestamp();

    RETURN NEW;
END;
$$;

CREATE TRIGGER words_bump_version
BEFORE UPDATE ON words
FOR EACH ROW
EXECUTE FUNCTION pal_bump_word_version();

CREATE TABLE word_sync_receipts (
    user_id UUID NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,

    operation_id UUID NOT NULL,

    request_hash BYTEA NOT NULL,

    applied_at TIMESTAMPTZ
        NOT NULL DEFAULT now(),

    PRIMARY KEY (user_id, operation_id)
);

COMMIT;