DROP INDEX IF EXISTS words_user_created_idx;

ALTER TABLE words DROP CONSTRAINT IF EXISTS words_collection_owner_fkey;
ALTER TABLE words ADD CONSTRAINT words_collection_id_fkey
    FOREIGN KEY (collection_id) REFERENCES collections (id) ON DELETE SET NULL;
ALTER TABLE collections DROP CONSTRAINT IF EXISTS collections_id_user_key;

DROP INDEX IF EXISTS collections_user_name_lower_idx;
CREATE UNIQUE INDEX collections_name_lower_idx ON collections (lower(name));

ALTER TABLE collections DROP COLUMN user_id;
ALTER TABLE words DROP COLUMN user_id;