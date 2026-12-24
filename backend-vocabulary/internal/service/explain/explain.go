package explain

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

// Explainer - what the service needs from an AI provider. Gemini is one implementation.
type Explainer interface {
	Explain(ctx context.Context, in domain.ExplainInput) (domain.Explanation, error)
}

// WordFinder - lookup in the user's dictionary (implemented by the word repository).
type WordFinder interface {
	FindByEN(ctx context.Context, userID uuid.UUID, en string) (domain.Word, error)
}

type Service struct {
	explainer Explainer
	words     WordFinder
}

func NewService(explainer Explainer, words WordFinder) *Service {
	return &Service{explainer: explainer, words: words}
}

func (s *Service) Explain(ctx context.Context, userID uuid.UUID, en, ru string) (domain.Explanation, error) {
	in, err := domain.NewExplainInput(en, ru)
	if err != nil {
		return domain.Explanation{}, err
	}

	found, err := s.find(ctx, userID, in.EN)
	if err != nil {
		return domain.Explanation{}, err
	}

	result, err := s.explainer.Explain(ctx, in)
	if err != nil {
		return domain.Explanation{}, err
	}

	if found == nil && result.Headword != "" && !strings.EqualFold(result.Headword, in.EN) {
		found, err = s.find(ctx, userID, result.Headword)
		if err != nil {
			return domain.Explanation{}, err
		}
	}

	result.DictionaryWord = found
	return result, nil
}

// find returns nil, nil when the word is not in the dictionary: for the caller "not found" is a normal answer.
func (s *Service) find(ctx context.Context, userID uuid.UUID, en string) (*domain.Word, error) {
	word, err := s.words.FindByEN(ctx, userID, en)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &word, nil
}
