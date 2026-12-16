package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/user"
)


type UserRepo interface {
	CreateUser(ctx context.Context, user domain.User) (uuid.UUID ,error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
}



type AuthService struct {
	userRepo UserRepo
}

func NewAuthService(userRepo UserRepo) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}


func (s *AuthService) SignUp(ctx context.Context, userDTO domain.SignUpDTO) (uuid.UUID, error) {
	

	if err := userDTO.Validate(); err != nil {
		return uuid.Nil, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(userDTO.Password), bcrypt.DefaultCost) // In a real application, hash the password before storing it
	
	if err != nil {
		return uuid.Nil, err
	}

	newUser := domain.User{
		Email:        userDTO.Email,
		Username:     userDTO.Username,
		PasswordHash: string(passwordHash), // In a real application, hash the password before storing it
	}
		
	return s.userRepo.CreateUser(ctx, newUser)
}


func (s *AuthService) SignIn(ctx context.Context, userDTO domain.SignInDTO) (domain.User, error){

	if err := userDTO.Validate(); err != nil {
		return domain.User{}, err
	}

	user, err := s.userRepo.GetUserByEmail(ctx, userDTO.Email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return domain.User{}, domain.ErrInvalidEmailOrPassword
		}
		return domain.User{}, err
	}

	// check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(userDTO.Password)); err != nil {
		return domain.User{}, domain.ErrInvalidEmailOrPassword
	}

	// sign token
	return user, nil
	
}
