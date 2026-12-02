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

// ExplainInput - what we ask the AI about: a word or a phrase, and optionally the learner's own translation.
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

// Synonym - a synonym with a short Russian note about how it differs.
type Synonym struct {
	Word string
	Note string
}

// Explanation - the AI answer for a word or phrase.
type Explanation struct {
	Headword    string    
	Translation string    // translate in russian
	Explanation string    // word explanation in russian
	Nuances     []string  // nuances in russian
	Synonyms    []Synonym 
	Examples    []string  // examples in english
	Level       Level     // level CEFR

	DictionaryWord *Word // word from vocabulary if its there
}

// RawExplanation - an unchecked AI answer.
type RawExplanation struct {
	Headword    string
	Translation string
	Explanation string
	Nuances     []string
	Synonyms    []Synonym
	Examples    []string
	Level       string
}

const (
	maxNuances  = 4
	maxSynonyms = 5
	maxExamples = 5
)

// NewExplanation checks what the AI returned: models sometimes break the format.
func NewExplanation(raw RawExplanation) (Explanation, error) {
	e := Explanation{
		Headword:    strings.TrimSpace(raw.Headword),
		Translation: strings.TrimSpace(raw.Translation),
		Explanation: strings.TrimSpace(raw.Explanation),
		Nuances:     cleanStrings(raw.Nuances, maxNuances),
		Examples:    cleanStrings(raw.Examples, maxExamples),
		Level:       Level(strings.ToUpper(strings.TrimSpace(raw.Level))),
	}
	for _, s := range raw.Synonyms {
		word := strings.TrimSpace(s.Word)
		if word == "" {
			continue
		}
		e.Synonyms = append(e.Synonyms, Synonym{Word: word, Note: strings.TrimSpace(s.Note)})
		if len(e.Synonyms) == maxSynonyms {
			break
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
		return Explanation{}, fmt.Errorf("%w: unknown level %q", ErrAIBadResponse, raw.Level)
	}
	return e, nil
}

func cleanStrings(items []string, limit int) []string {
	var out []string
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
			if len(out) == limit {
				break
			}
		}
	}
	return out
}