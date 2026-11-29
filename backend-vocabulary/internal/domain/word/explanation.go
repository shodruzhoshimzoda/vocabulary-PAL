package domain

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

type Level string

const (
	LevelA1 Level = "A1"
	LevelA2 Level = "A2"
	LevelB1 Level = "B1"
	LevelB2 Level = "B2"
	LevelC1 Level = "C1"
	LevelC2 Level = "C2"
)

var Levels = []Level{LevelA1, LevelA2, LevelB1, LevelB2, LevelC1, LevelC2}

func (l Level) Valid() bool {
	for _, v := range Levels {
		if l == v {
			return true
		}
	}
	return false
}

var (
	ErrAINotConfigured = errors.New("ai is not configured")
	ErrAIRateLimited   = errors.New("ai rate limit exceeded")
	ErrAIUnavailable   = errors.New("ai provider unavailable")
	ErrAIBadResponse   = errors.New("ai returned an invalid response")
)

// ExplainInput - what we ask the AI about.
type ExplainInput struct {
	EN string
	RU string
}

func NewExplainInput(en, ru string) (ExplainInput, error) {
	in := ExplainInput{EN: strings.TrimSpace(en), RU: strings.TrimSpace(ru)}

	fields := map[string]string{}
	if in.EN == "" {
		fields["en"] = "required"
	} else if utf8.RuneCountInString(in.EN) > MaxWordLen {
		fields["en"] = "too long"
	}
	if utf8.RuneCountInString(in.RU) > MaxWordLen {
		fields["ru"] = "too long"
	}

	if len(fields) > 0 {
		return ExplainInput{}, &ValidationError{Fields: fields}
	}
	return in, nil
}

// Explanation - the AI answer for one word.
type Explanation struct {
	Translation string   // translate to russian
	Explanation string   // explain in russion
	Examples    []string // some examples in english
	Level       Level    //  CEFR level
}

// NewExplanation checks what the AI returned: models sometimes break the format.
func NewExplanation(translation, explanation string, examples []string, level string) (Explanation, error) {
	e := Explanation{
		Translation: strings.TrimSpace(translation),
		Explanation: strings.TrimSpace(explanation),
		Level:       Level(strings.ToUpper(strings.TrimSpace(level))),
	}
	for _, example := range examples {
		if example = strings.TrimSpace(example); example != "" {
			e.Examples = append(e.Examples, example)
		}
	}

	switch {
	case e.Translation == "":
		return Explanation{}, fmt.Errorf("%w: empty translation", ErrAIBadResponse)
	case e.Explanation == "":
		return Explanation{}, fmt.Errorf("%w: empty explanation", ErrAIBadResponse)
	case len(e.Examples) == 0:
		return Explanation{}, fmt.Errorf("%w: no examples", ErrAIBadResponse)
	case !e.Level.Valid():
		return Explanation{}, fmt.Errorf("%w: unknown level %q", ErrAIBadResponse, level)
	}
	return e, nil
}