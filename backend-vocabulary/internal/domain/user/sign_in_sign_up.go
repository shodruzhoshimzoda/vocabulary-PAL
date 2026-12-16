package domain

import (
	"errors"
	"net/mail"
	"strings"

)

var (
	ErrEmailRequired    error = errors.New("email is required")
	ErrPasswordRequired error = errors.New("password is required")
)

/*	 Registration		*/
type SignUpDTO struct {
	Email    string `json:"email"`
	Username string  `json:"username"`
	Password string `json:"password"`
}

func (r *SignUpDTO) Validate() error {

	//  clean email from different tabs anв spaces
	r.Email = strings.TrimSpace(r.Email)

	if r.Email == "" {
		return ErrEmailRequired
	}

	if _, err := mail.ParseAddress(r.Email); err != nil {
		return ErrInvalidEmailOrPassword
	}

	//username: trim spaces, then check the rules

	r.Username = strings.TrimSpace(r.Username)
	if err := ValidateUsername(r.Username); err != nil {
		return err
	}

	if r.Password == "" {
		return ErrPasswordRequired
	}

	// strict rules for a NEW password: length, allowed characters, letter case, digit
	if err := ValidatePassword(r.Password); err != nil {
		
    return err
}

	return nil
}

/*	Authentication	*/

type SignInDTO struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (l *SignInDTO) Validate() error {

	l.Email = strings.TrimSpace(l.Email)
	if l.Password == "" {
		return ErrPasswordRequired
	}
	if l.Email == "" {
		return ErrEmailRequired
	}

	if _, err := mail.ParseAddress(l.Email); err != nil {
		return ErrInvalidEmailOrPassword
	}

	return nil
}