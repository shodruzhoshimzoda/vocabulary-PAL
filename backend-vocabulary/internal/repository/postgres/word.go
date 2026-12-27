package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	domain_word "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

type WordRepo struct {
	pool *pgxpool.Pool
}

func NewWordRepo(pool *pgxpool.Pool) *WordRepo {
	return &WordRepo{
		pool: pool,
	}
}

const wordColumns = `id, en, ru, info, level, collection_id, is_favorite, created_at, updated_at, version`

func scanWord(row pgx.Row) (domain_word.Word, error) {
	var word domain_word.Word

	err := row.Scan(
		&word.ID,
		&word.EN,
		&word.RU,
		&word.Info,
		&word.Level,
		&word.CollectionID,
		&word.IsFavorite,
		&word.CreatedAt,
		&word.UpdatedAt,
		&word.Version,
	)

	return word, err
}
func (r *WordRepo) Create(ctx context.Context, userID uuid.UUID, wordInput domain_word.WordInput) (domain_word.Word, error) {
	word, err := scanWord(r.pool.QueryRow(ctx,
		`INSERT INTO words (user_id, en, ru, info, level, collection_id) VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+wordColumns,
		userID, wordInput.EN, wordInput.RU, wordInput.Info, wordInput.Level, wordInput.CollectionID,
	))
	if isForeignKeyViolation(err) {
		return domain_word.Word{}, domain_word.ErrCollectionNotFound
	}
	return word, err
}

func (r *WordRepo) List(ctx context.Context, userID uuid.UUID) ([]domain_word.Word, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+wordColumns+` FROM words WHERE user_id = $1 ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	words := []domain_word.Word{}
	for rows.Next() {
		w, err := scanWord(rows)
		if err != nil {
			return nil, err
		}
		words = append(words, w)
	}
	return words, rows.Err()
}

func (r *WordRepo) Update(ctx context.Context, userID, id uuid.UUID, wordInput domain_word.WordInput) (domain_word.Word, error) {
	w, err := scanWord(r.pool.QueryRow(ctx,
		`UPDATE words SET en = $3, ru = $4, info = $5, level = $6, collection_id = $7, updated_at = now() WHERE id = $1 AND user_id = $2 RETURNING `+wordColumns,
		id, userID, wordInput.EN, wordInput.RU, wordInput.Info, wordInput.Level, wordInput.CollectionID,
	))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain_word.Word{}, domain_word.ErrNotFound
	case isForeignKeyViolation(err):
		return domain_word.Word{}, domain_word.ErrCollectionNotFound
	}
	return w, err
}

func (r *WordRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM words WHERE id = $1 AND user_id= $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain_word.ErrNotFound
	}
	return nil
}

func (r *WordRepo) Get(ctx context.Context, userID, id uuid.UUID) (domain_word.Word, error) {

	query := `SELECT ` + wordColumns + " FROM words WHERE id = $1 AND user_id = $2"

	word, err := scanWord(r.pool.QueryRow(ctx, query, id, userID))
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return domain_word.Word{}, domain_word.ErrNotFound
		}
		return domain_word.Word{}, err
	}

	return word, err

}

// Make the word favorite
func (r *WordRepo) SetFavorite(ctx context.Context, userID, id uuid.UUID, isFavorite bool) (domain_word.Word, error) {
	word, err := scanWord(r.pool.QueryRow(ctx,
		`UPDATE words SET is_favorite = $3, updated_at = now() WHERE id = $1 AND user_id = $2 RETURNING `+wordColumns,
		id, userID, isFavorite,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain_word.Word{}, domain_word.ErrNotFound
	}
	return word, err
}

// FindByEN looks a word up by its English text, ignoring case.
func (r *WordRepo) FindByEN(ctx context.Context, userID uuid.UUID, en string) (domain_word.Word, error) {
	word, err := scanWord(r.pool.QueryRow(ctx,
		`SELECT `+wordColumns+` FROM words WHERE user_id = $1 AND lower(en) = lower($2) ORDER BY created_at DESC LIMIT 1`,
		userID, en,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain_word.Word{}, domain_word.ErrNotFound
	}
	return word, err
}

// Import saves many words in one transaction: either everything is saved or nothing.
// With skipDuplicates, words that already exist (same English text, ignoring case) are skipped.
// Collections are looked up by name (ignoring case) and created when missing.
func (r *WordRepo) Import(ctx context.Context, userID uuid.UUID, items []domain_word.ImportItem, skipDuplicates bool) (domain_word.ImportResult, error) {
	var result domain_word.ImportResult

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// the words ehich already in vocabulary
	known := map[string]bool{}
	rows, err := tx.Query(ctx, `SELECT en FROM words WHERE user_id=$1`, userID)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var en string
		if err := rows.Scan(&en); err != nil {
			rows.Close()
			return result, err
		}
		known[strings.ToLower(en)] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return result, err
	}

	// collections sorted by names
	collections := map[string]uuid.UUID{}
	rows, err = tx.Query(ctx, `SELECT id, name FROM collections WHERE user_id=$1`, userID)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var (
			id   uuid.UUID
			name string
		)
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return result, err
		}
		collections[strings.ToLower(name)] = id
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return result, err
	}

	for _, item := range items {
		key := strings.ToLower(item.Word.EN)
		if skipDuplicates && known[key] {
			result.Skipped++
			continue
		}
		known[key] = true

		in := item.Word
		if item.CollectionName != "" {
			collectionKey := strings.ToLower(item.CollectionName)
			id, ok := collections[collectionKey]
			if !ok {
				err := tx.QueryRow(ctx,
					`INSERT INTO collections (user_id,	name, kind) VALUES ($1, $2, $3) RETURNING id`,
					userID, item.CollectionName, item.CollectionKind,
				).Scan(&id)
				if isUniqueViolation(err) {
					return result, domain_word.ErrCollectionExists
				}
				if err != nil {
					return result, err
				}
				collections[collectionKey] = id
				result.CollectionsCreated++
			}
			in.CollectionID = &id
		}

		// clock_timestamp(), а не now(): now() одинаково для всей транзакции, и порядок слов потерялся бы
		_, err := tx.Exec(ctx,
			`INSERT INTO words (user_id, en, ru, info, level, collection_id, is_favorite, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, clock_timestamp(), clock_timestamp())`,
			userID, in.EN, in.RU, in.Info, in.Level, in.CollectionID, item.IsFavorite,
		)
		if err != nil {
			return result, err
		}
		result.Created++
	}

	if err := tx.Commit(ctx); err != nil {
		return result, err
	}
	return result, nil
}
