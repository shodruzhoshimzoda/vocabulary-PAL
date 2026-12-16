package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/user"
)




type UserRepository struct {
	db 	*pgxpool.Pool	
}



func NewUserRepository(db *pgxpool.Pool) *UserRepository{
	return &UserRepository{
		db: db,
	}
}


func (db *UserRepository) CreateUser(ctx context.Context, user domain.User) (uuid.UUID, error) {

	query := `
				INSERT INTO users (email, username, password_hash, created_at, updated_at)
					VALUES ($1, $2, $3, $4, $5)
				
					RETURNING uuid
			`
	
	now := time.Now().UTC()

	user.CreatedAt = now
	user.UpdatedAt = now


	err := db.db.QueryRow(ctx, query, user.Email, user.Username, user.PasswordHash, user.CreatedAt, user.UpdatedAt).Scan(&user.UUID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			
			return uuid.Nil, domain.ErrUserAlreadyExists
		}
		return uuid.Nil, err
	}

	return user.UUID, nil

	


}


func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {

		query := `
		SELECT uuid, email, COALESCE(username, ''), password_hash, created_at, updated_at
		FROM users
		WHERE email = $1`
	var user domain.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.UUID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, err
	}
	return user, nil

}
