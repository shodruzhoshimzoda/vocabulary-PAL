package auth

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error)
	FindUserByEmail(ctx context.Context, email string) (domain.User, string, error)
	CountUsers(ctx context.Context) (int, error)
	CreateSession(ctx context.Context, tokenHash []byte, userID uuid.UUID, expiresAt time.Time, userAgent string) error
	FindUserBySession(ctx context.Context, tokenHash []byte) (domain.User, error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
	DeleteExpiredSessions(ctx context.Context, userID uuid.UUID) error
}

type Service struct {
	repo             Repository
	registrationOpen bool
	sessionTTL       time.Duration
	dummyHash        string
}

// NewService: if registrationOpen = false, registration is allowed only for the first user; after that, it is closed. This is useful for a private instance of the service.
func NewService(repo Repository, registrationOpen bool, sessionTTL time.Duration) (*Service, error) {
	

	dummy, err := HashPassword("dummy-password-for-timing")
	if err != nil {
		return nil, err
	}
	return &Service{repo: repo, registrationOpen: registrationOpen, sessionTTL: sessionTTL, dummyHash: dummy}, nil
}

func (s *Service) Register(ctx context.Context, email, password, userAgent string) (domain.User, string, error) {
	reg, err := domain.NewRegistration(email, password)
	if err != nil {
		return domain.User{}, "", err
	}

	if !s.registrationOpen {
		count, err := s.repo.CountUsers(ctx)
		if err != nil {
			return domain.User{}, "", err
		}
		if count > 0 {
			return domain.User{}, "", domain.ErrRegistrationClosed
		}
	}

	hash, err := HashPassword(reg.Password)
	if err != nil {
		return domain.User{}, "", err
	}
	user, err := s.repo.CreateUser(ctx, reg.Email, hash)
	if err != nil {
		return domain.User{}, "", err
	}

	token, err := s.startSession(ctx, user.ID, userAgent)
	if err != nil {
		return domain.User{}, "", err
	}
	return user, token, nil
}

func (s *Service) Login(ctx context.Context, email, password, userAgent string) (domain.User, string, error) {

	if utf8.RuneCountInString(password) > domain.MaxPasswordLen {
		_, _ = VerifyPassword(password, s.dummyHash)
		return domain.User{}, "", domain.ErrInvalidCredentials
	}

	user, hash, err := s.repo.FindUserByEmail(ctx, domain.NormalizeEmail(email))
	if errors.Is(err, domain.ErrUserNotFound) {
		_, _ = VerifyPassword(password, s.dummyHash)
		return domain.User{}, "", domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.User{}, "", err
	}

	ok, err := VerifyPassword(password, hash)
	if err != nil {
		return domain.User{}, "", err
	}
	if !ok {
		return domain.User{}, "", domain.ErrInvalidCredentials
	}

	token, err := s.startSession(ctx, user.ID, userAgent)
	if err != nil {
		return domain.User{}, "", err
	}
	return user, token, nil
}

// Authenticate finds the user by a session token. Used by the middleware on every request.
func (s *Service) Authenticate(ctx context.Context, token string) (domain.User, error) {
	user, err := s.repo.FindUserBySession(ctx, hashToken(token))
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, domain.ErrUnauthorized
	}
	return user, err
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteSession(ctx, hashToken(token))
}

func (s *Service) startSession(ctx context.Context, userID uuid.UUID, userAgent string) (string, error) {
	token, hash, err := newToken()
	if err != nil {
		return "", err
	}

	// Delete all expired sessions for this user. This is a good place to do it, because we know the user is active.
	_ = s.repo.DeleteExpiredSessions(ctx, userID)

	if err := s.repo.CreateSession(ctx, hash, userID, time.Now().Add(s.sessionTTL), userAgent); err != nil {
		return "", err
	}
	return token, nil
}