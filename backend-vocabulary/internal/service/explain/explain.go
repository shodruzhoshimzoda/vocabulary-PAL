package explain

import (
	"context"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

// Explainer - what the service needs from an AI provider. Gemini is one implementation.
type Explainer interface {
	Explain(ctx context.Context, in domain.ExplainInput) (domain.Explanation, error)
}

type Service struct {
	explainer Explainer
}

func NewService(explainer Explainer) *Service {
	return &Service{explainer: explainer}
}

func (s *Service) Explain(ctx context.Context, en, ru string) (domain.Explanation, error) {
	in, err := domain.NewExplainInput(en, ru)
	if err != nil {
		return domain.Explanation{}, err
	}
	return s.explainer.Explain(ctx, in)
}