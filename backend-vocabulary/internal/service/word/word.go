package service

import (
	"context"

	"github.com/google/uuid"
	domain_word "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

// The DB layer must meet the needs of the service layer handlers.
type WordRepository interface {
	Create(ctx context.Context, in domain_word.WordInput) (domain_word.Word, error)
	List(ctx context.Context) ([]domain_word.Word, error)
	Update(ctx context.Context, id uuid.UUID, in domain_word.WordInput) (domain_word.Word, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Get(ctx context.Context, id uuid.UUID) (domain_word.Word, error)
	SetFavorite(ctx context.Context, id uuid.UUID, isFavorite bool) (domain_word.Word, error)
	
}

type WordService struct {
	repo WordRepository
}

func NewWordService(repo WordRepository) *WordService {
	return &WordService{
		repo: repo,
	}
}

// Create - create word service
func (w *WordService) Create(ctx context.Context, en, ru, info, level string, collectionID *uuid.UUID) (domain_word.Word, error) {
	word, err := domain_word.NewWordInput(en, ru, info, level)
	if err != nil {
		return domain_word.Word{}, err
	}
	word.CollectionID = collectionID
	return w.repo.Create(ctx, word)
}

func (w *WordService) Get(ctx context.Context, id uuid.UUID) (domain_word.Word, error) {
	word, err := w.repo.Get(ctx, id)
	if err != nil {
		return domain_word.Word{}, err
	}

	return word, nil
}

// List - Get all the  words from the list
func (w *WordService) List(ctx context.Context) ([]domain_word.Word, error) {
	return w.repo.List(ctx)
}

// Update specific word in the list
func (w *WordService) Update(ctx context.Context, id uuid.UUID, en, ru, info, level string, collectionID *uuid.UUID) (domain_word.Word, error) {

	word, err := domain_word.NewWordInput(en, ru, info, level)
	if err != nil {
		return domain_word.Word{}, err
	}
	word.CollectionID = collectionID

	return w.repo.Update(ctx, id, word)
}



func (w *WordService) Delete(ctx context.Context, id uuid.UUID) error {
	return w.repo.Delete(ctx, id)
}


func (w *WordService) SetFavorite(ctx context.Context, id uuid.UUID, isFavorite bool) (domain_word.Word, error) {
	return w.repo.SetFavorite(ctx, id, isFavorite)
}