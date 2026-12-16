package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrUserNotFound		  = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidEmailOrPassword = errors.New("invalid email or password") 
)


// User domain describe users
type User struct {
	ID 	 				int64			`json:"id"`
	UUID 				uuid.UUID 		`json:"uuid"`
	Email				string			`json:"email"`
	Username			string			`json:"username"`
	PasswordHash  		string			`json:"-"`
	CreatedAt 			time.Time		`json:"created_at"`
	UpdatedAt 			time.Time		`json:"updated_at"`


}

