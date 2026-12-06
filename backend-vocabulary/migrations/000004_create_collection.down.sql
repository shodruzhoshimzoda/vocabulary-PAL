DROP INDEX IF EXISTS words_collection_id_idx;
ALTER TABLE words DROP COLUMN IF EXISTS collection_id;
DROP TABLE IF EXISTS collections;