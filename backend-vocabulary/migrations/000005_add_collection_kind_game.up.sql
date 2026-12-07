ALTER TABLE collections DROP CONSTRAINT IF EXISTS collections_kind_check;
ALTER TABLE collections ADD CONSTRAINT collections_kind_check
    CHECK (kind IN ('movie', 'series', 'book', 'game', 'other'));