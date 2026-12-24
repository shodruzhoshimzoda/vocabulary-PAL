
DO $$
BEGIN
    IF (EXISTS (SELECT 1 FROM words) OR EXISTS (SELECT 1 FROM collections))
       AND NOT EXISTS (SELECT 1 FROM users) THEN
        RAISE EXCEPTION 'No users found, but words or collections exist. Please create at least one user before running this migration.';
    END IF;
END $$;

ALTER TABLE words       ADD COLUMN user_id UUID REFERENCES users (id) ON DELETE CASCADE;
ALTER TABLE collections ADD COLUMN user_id UUID REFERENCES users (id) ON DELETE CASCADE;

-- All existing words and collections will be assigned to the first user in the users table.
UPDATE words       SET user_id = (SELECT id FROM users ORDER BY created_at LIMIT 1) WHERE user_id IS NULL;
UPDATE collections SET user_id = (SELECT id FROM users ORDER BY created_at LIMIT 1) WHERE user_id IS NULL;

ALTER TABLE words       ALTER COLUMN user_id SET NOT NULL;
ALTER TABLE collections ALTER COLUMN user_id SET NOT NULL;


DROP INDEX collections_name_lower_idx;
CREATE UNIQUE INDEX collections_user_name_lower_idx ON collections (user_id, lower(name));

-- Update foreign key constraint on words to reference both collection_id and user_id
ALTER TABLE collections ADD CONSTRAINT collections_id_user_key UNIQUE (id, user_id);
ALTER TABLE words DROP CONSTRAINT words_collection_id_fkey;
ALTER TABLE words ADD CONSTRAINT words_collection_owner_fkey
    FOREIGN KEY (collection_id, user_id) REFERENCES collections (id, user_id)
    ON DELETE SET NULL (collection_id);

CREATE INDEX words_user_created_idx ON words (user_id, created_at DESC);