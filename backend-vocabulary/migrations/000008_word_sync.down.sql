BEGIN;

DROP TABLE word_sync_receipts;

DROP TRIGGER words_bump_version ON words;

DROP FUNCTION pal_bump_word_version();

ALTER TABLE words
DROP COLUMN version;

COMMIT;