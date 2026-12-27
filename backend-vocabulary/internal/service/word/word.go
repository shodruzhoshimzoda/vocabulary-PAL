package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	domain_word "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

// The DB layer must meet the needs of the service layer handlers.
type WordRepository interface {
	Sync( ctx context.Context,userID uuid.UUID,op domain_word.SyncCommand,) error

	Create(ctx context.Context, userID uuid.UUID, in domain_word.WordInput) (domain_word.Word, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain_word.Word, error)
	Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, in domain_word.WordInput) (domain_word.Word, error)
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
	Get(ctx context.Context, userID uuid.UUID, id uuid.UUID) (domain_word.Word, error)
	SetFavorite(ctx context.Context, userID uuid.UUID, id uuid.UUID, isFavorite bool) (domain_word.Word, error)
	Import(ctx context.Context, userID uuid.UUID, items []domain_word.ImportItem, skipDuplicates bool) (domain_word.ImportResult, error)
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
func (w *WordService) Create(ctx context.Context, userID uuid.UUID, en, ru, info, level string, collectionID *uuid.UUID) (domain_word.Word, error) {
	word, err := domain_word.NewWordInput(en, ru, info, level)
	if err != nil {
		return domain_word.Word{}, err
	}
	word.CollectionID = collectionID
	return w.repo.Create(ctx, userID, word)
}

func (w *WordService) Get(ctx context.Context, userID uuid.UUID, id uuid.UUID) (domain_word.Word, error) {
	word, err := w.repo.Get(ctx, userID, id)
	if err != nil {
		return domain_word.Word{}, err
	}

	return word, nil
}

// List - Get all the  words from the list
func (w *WordService) List(ctx context.Context, userID uuid.UUID) ([]domain_word.Word, error) {
	return w.repo.List(ctx, userID)
}

// Update specific word in the list
func (w *WordService) Update(ctx context.Context, userID, id uuid.UUID, en, ru, info, level string, collectionID *uuid.UUID) (domain_word.Word, error) {

	word, err := domain_word.NewWordInput(en, ru, info, level)
	if err != nil {
		return domain_word.Word{}, err
	}
	word.CollectionID = collectionID

	return w.repo.Update(ctx, userID, id, word)
}

func (w *WordService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return w.repo.Delete(ctx, userID, id)
}

func (w *WordService) SetFavorite(ctx context.Context, userID, id uuid.UUID, isFavorite bool) (domain_word.Word, error) {
	return w.repo.SetFavorite(ctx, userID, id, isFavorite)
}

// Import checks every entry of an import file and saves the valid ones in one go.
// Invalid entries are not an error of the whole import: they are returned in Failed.
func (w *WordService) Import(ctx context.Context, userID uuid.UUID, raw []domain_word.RawImportItem, skipDuplicates bool) (domain_word.ImportResult, error) {
	if len(raw) == 0 {
		return domain_word.ImportResult{}, &domain_word.ValidationError{Fields: map[string]string{"words": "required"}}
	}
	if len(raw) > domain_word.MaxImportWords {
		return domain_word.ImportResult{}, &domain_word.ValidationError{Fields: map[string]string{"words": "too many"}}
	}

	items := make([]domain_word.ImportItem, 0, len(raw))
	var failed []domain_word.ImportFailure
	for i, r := range raw {
		item, err := domain_word.NewImportItem(r)
		var ve *domain_word.ValidationError
		if errors.As(err, &ve) {
			failed = append(failed, domain_word.ImportFailure{Index: i + 1, EN: strings.TrimSpace(r.EN), Fields: ve.Fields})
			continue
		}
		if err != nil {
			return domain_word.ImportResult{}, err
		}
		items = append(items, item)
	}

	var result domain_word.ImportResult
	if len(items) > 0 {
		var err error
		result, err = w.repo.Import(ctx, userID, items, skipDuplicates)
		if err != nil {
			return domain_word.ImportResult{}, err
		}
	}
	result.Failed = failed
	return result, nil
}
