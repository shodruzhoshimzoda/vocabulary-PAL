package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	MaxWordLen = 100
	MaxInfoLen = 2000
)

var (
	ErrNotFound = errors.New("word not found")
)

type Word struct {
	ID       		uuid.UUID
	Version         int64
	EN         		string   
	RU         		string   
	Info       		string
	IsFavorite		bool
	Level 			Level
	CollectionID 	*uuid.UUID
	CreatedAt 		time.Time 
	UpdatedAt 		time.Time 
}

type WordInput struct {
	EN   	string 
	RU   	string 
	Info 	string
	Level	Level
	CollectionID *uuid.UUID
}

type ValidationError struct {
	Fields map[string]string
}

func (v *ValidationError) Error() string {
	return "validation failed"
}

func NewWordInput(en, ru, info string, level string) (WordInput, error) {

	word := WordInput{
		EN:   strings.TrimSpace(en),
		RU:   strings.TrimSpace(ru),
		Info: strings.TrimSpace(info),
		Level: Level(strings.ToUpper(strings.TrimSpace(level))),
			
	}

	// validate our word
	fields := map[string]string{}

	validate := func(name, value string, max int, required bool) {
		if required && value == "" {
			fields[name] = "required"
			return
		}
		if utf8.RuneCountInString(value) > max {
			fields[name] = "too long"
		}
	}
	validate("en", word.EN, MaxWordLen, true)
	validate("ru", word.RU, MaxWordLen, true)
	validate("info", word.Info, MaxInfoLen, false)
	validate("info", word.Info, MaxInfoLen, false)
	if word.Level != "" && !word.Level.Valid() {
		fields["level"] = "invalid"
	}

	if len(fields) > 0 {
		return WordInput{}, &ValidationError{Fields: fields}
	}
	return word, nil

}
