package postgres

import (
	"context"
	"errors"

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
const wordColumns = `id, en, ru, info, level, collection_id, is_favorite, created_at, updated_at`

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
	)

	return word, err
}
func (r *WordRepo) Create(ctx context.Context, wordInput domain_word.WordInput) (domain_word.Word, error) {
	word, err := scanWord(r.pool.QueryRow(ctx,
		`INSERT INTO words (en, ru, info, level, collection_id) VALUES ($1, $2, $3, $4, $5) RETURNING `+wordColumns,
		wordInput.EN, wordInput.RU, wordInput.Info, wordInput.Level, wordInput.CollectionID,
	))
	if isForeignKeyViolation(err) {
		return domain_word.Word{}, domain_word.ErrCollectionNotFound
	}
	return word, err
}

func (r *WordRepo) List(ctx context.Context) ([]domain_word.Word, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+wordColumns+` FROM words ORDER BY created_at DESC, id DESC`)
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

func (r *WordRepo) Update(ctx context.Context, id uuid.UUID, wordInput domain_word.WordInput) (domain_word.Word, error) {
	w, err := scanWord(r.pool.QueryRow(ctx,
		`UPDATE words SET en = $2, ru = $3, info = $4, level = $5, collection_id = $6, updated_at = now() WHERE id = $1 RETURNING `+wordColumns,
		id, wordInput.EN, wordInput.RU, wordInput.Info, wordInput.Level, wordInput.CollectionID,
	))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain_word.Word{}, domain_word.ErrNotFound
	case isForeignKeyViolation(err):
		return domain_word.Word{}, domain_word.ErrCollectionNotFound
	}
	return w, err
}

func (r *WordRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM words WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain_word.ErrNotFound
	}
	return nil
}

func (r *WordRepo) Get(ctx context.Context, id uuid.UUID) (domain_word.Word, error) {

	query := `SELECT ` + wordColumns + " FROM words WHERE id = $1"

	word, err := scanWord(r.pool.QueryRow(ctx, query, id))
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return domain_word.Word{}, domain_word.ErrNotFound
		}
		return domain_word.Word{}, err
	}

	return word, err

}

// Make the word favorite
func (r *WordRepo) SetFavorite(ctx context.Context, id uuid.UUID, isFavorite bool) (domain_word.Word, error) {
	word, err := scanWord(r.pool.QueryRow(ctx,
		`UPDATE words SET is_favorite = $2, updated_at = now() WHERE id = $1 RETURNING `+wordColumns,
		id, isFavorite,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain_word.Word{}, domain_word.ErrNotFound
	}
	return word, err
}


// FindByEN looks a word up by its English text, ignoring case.
func (r *WordRepo) FindByEN(ctx context.Context, en string) (domain_word.Word, error) {
	word, err := scanWord(r.pool.QueryRow(ctx,
		`SELECT `+wordColumns+` FROM words WHERE lower(en) = lower($1) ORDER BY created_at DESC LIMIT 1`,
		en,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain_word.Word{}, domain_word.ErrNotFound
	}
	return word, err
}