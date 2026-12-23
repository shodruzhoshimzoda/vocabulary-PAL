package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

type CollectionRepo struct {
	pool *pgxpool.Pool
}

func NewCollectionRepo(pool *pgxpool.Pool) *CollectionRepo {
	return &CollectionRepo{pool: pool}
}

const collectionColumns = `id, name, kind, created_at, updated_at`

func scanCollection(row pgx.Row) (domain.Collection, error) {
	var collection domain.Collection
	err := row.Scan(&collection.ID, &collection.Name, &collection.Kind, &collection.CreatedAt, &collection.UpdatedAt)
	return collection, err
}

func (r *CollectionRepo) Create(ctx context.Context, userID uuid.UUID, collectionInput domain.CollectionInput) (domain.Collection, error) {
	collection, err := scanCollection(r.pool.QueryRow(ctx,
		`INSERT INTO collections (user_id,name, kind) VALUES ($1, $2,$3) RETURNING `+collectionColumns,
		userID, collectionInput.Name, collectionInput.Kind,
	))
	if isUniqueViolation(err) {
		return domain.Collection{}, domain.ErrCollectionExists
	}
	return collection, err
}

func (r *CollectionRepo) List(ctx context.Context, userID uuid.UUID) ([]domain.Collection, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+collectionColumns+` FROM collections WHERE user_id=$1 ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	collections := []domain.Collection{}
	for rows.Next() {
		collection, err := scanCollection(rows)
		if err != nil {
			return nil, err
		}
		collections = append(collections, collection)
	}
	return collections, rows.Err()
}

func (r *CollectionRepo) Update(ctx context.Context, userID, id uuid.UUID, collectionInput domain.CollectionInput) (domain.Collection, error) {
	collection, err := scanCollection(r.pool.QueryRow(ctx,
		`UPDATE collections SET name = $3, kind = $4, updated_at = now() WHERE id = $1 AND user_id = $2 RETURNING `+collectionColumns,
		id, userID, collectionInput.Name, collectionInput.Kind,
	))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.Collection{}, domain.ErrCollectionNotFound
	case isUniqueViolation(err):
		return domain.Collection{}, domain.ErrCollectionExists
	}
	return collection, err
}

// Delete removes the collection. Its words stay in the dictionary (collection_id becomes NULL).
func (r *CollectionRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM collections WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrCollectionNotFound
	}
	return nil
}
