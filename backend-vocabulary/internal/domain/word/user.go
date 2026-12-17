package domain

import (
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	MinPasswordLen = 8
	MaxPasswordLen = 64
	MaxEmailLen    = 254
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email already registered")
	ErrRegistrationClosed = errors.New("registration is closed")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrUserNotFound       = errors.New("user not found")
)

type User struct {
	ID        uuid.UUID
	Email     string
	CreatedAt time.Time
}

// NormalizeEmail makes emails comparable: "  User@Mail.COM " and "user@mail.com" are the same address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidEmail checks the shape of an already normalized address: name@domain.tld, no spaces, no "Name <...>" forms.
func ValidEmail(email string) bool {
	if email == "" || len(email) > MaxEmailLen || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	at := strings.LastIndex(email, "@")
	return strings.Contains(email[at+1:], ".")
}

// PasswordProblems returns the codes of the broken password rules; an empty list means the password is fine.
// Rules: 8-64 characters, at least one uppercase letter, one digit and one special character,
// and only English letters, digits and special characters (no spaces, no Cyrillic).
func PasswordProblems(password string) []string {
	var problems []string

	length := utf8.RuneCountInString(password)
	if length < MinPasswordLen {
		problems = append(problems, "too_short")
	}
	if length > MaxPasswordLen {
		problems = append(problems, "too_long")
	}

	var hasUpper, hasDigit, hasSpecial, hasBadChar bool
	for _, r := range password {
		switch {
		case r >= 'A' && r <= 'Z':
			hasUpper = true
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
			hasDigit = true
		case r > 0x20 && r < 0x7f: // оothers ASCII symbols: !"#$%&'()*+,-./:;<=>?@[\]^_`{|}~
			hasSpecial = true
		default: // space , and other symbols which are not ASCII (for instance, cyrillic letters)
			hasBadChar = true
		}
	}
	if !hasUpper {
		problems = append(problems, "no_upper")
	}
	if !hasDigit {
		problems = append(problems, "no_digit")
	}
	if !hasSpecial {
		problems = append(problems, "no_special")
	}
	if hasBadChar {
		problems = append(problems, "bad_chars")
	}
	return problems
}

// Registration - checked data for creating an account.
type Registration struct {
	Email    string
	Password string
}

func NewRegistration(email, password string) (Registration, error) {
	reg := Registration{Email: NormalizeEmail(email), Password: password}

	fields := map[string]string{}
	switch {
	case reg.Email == "":
		fields["email"] = "required"
	case !ValidEmail(reg.Email):
		fields["email"] = "invalid"
	}
	if problems := PasswordProblems(password); len(problems) > 0 {
		fields["password"] = strings.Join(problems, ",")
	}

	if len(fields) > 0 {
		return Registration{}, &ValidationError{Fields: fields}
	}
	return reg, nil
}