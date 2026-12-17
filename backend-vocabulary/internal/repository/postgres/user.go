package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	var user domain.User
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email, created_at`,
		email, passwordHash,
	).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if isUniqueViolation(err) {
		return domain.User{}, domain.ErrEmailTaken
	}
	return user, err
}

// FindUserByEmail returns the user and the stored password hash.
func (r *UserRepo) FindUserByEmail(ctx context.Context, email string) (domain.User, string, error) {
	var (
		user    domain.User
		hash string
	)
	err := r.pool.QueryRow(ctx,
		`SELECT id, email, created_at, password_hash FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Email, &user.CreatedAt, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, "", domain.ErrUserNotFound
	}
	return user, hash, err
}

func (r *UserRepo) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n)
	return n, err
}

func (r *UserRepo) CreateSession(ctx context.Context, tokenHash []byte, userID uuid.UUID, expiresAt time.Time, userAgent string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at, user_agent) VALUES ($1, $2, $3, $4)`,
		tokenHash, userID, expiresAt, userAgent,
	)
	return err
}

// FindUserBySession returns the owner of a session that has not expired yet.
func (r *UserRepo) FindUserBySession(ctx context.Context, tokenHash []byte) (domain.User, error) {
	var user domain.User
	err := r.pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.created_at
		   FROM sessions s JOIN users u ON u.id = s.user_id
		  WHERE s.token_hash = $1 AND s.expires_at > now()`,
		tokenHash,
	).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	return user, err
}

func (r *UserRepo) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (r *UserRepo) DeleteExpiredSessions(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND expires_at <= now()`, userID)
	return err
}