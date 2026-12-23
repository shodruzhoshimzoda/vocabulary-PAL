package collection

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

type CollectionRepository interface {
	Create(ctx context.Context, userID uuid.UUID, in domain.CollectionInput) (domain.Collection, error)
	List(ctx context.Context, 	userID uuid.UUID) ([]domain.Collection, error)
	Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, in domain.CollectionInput) (domain.Collection, error)
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
}

type CollectionService struct {
	repo CollectionRepository
}

func NewService(repo CollectionRepository) *CollectionService {
	return &CollectionService{repo: repo}
}

func (s *CollectionService) Create(ctx context.Context, userID uuid.UUID, name, kind string) (domain.Collection, error) {
	collection, err := domain.NewCollectionInput(name, kind)
	if err != nil {
		return domain.Collection{}, err
	}
	return s.repo.Create(ctx, userID, collection)
}

func (s *CollectionService) List(ctx context.Context, userID uuid.UUID) ([]domain.Collection, error) {
	return s.repo.List(ctx, userID)
}

func (s *CollectionService) Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, name, kind string) (domain.Collection, error) {
	collection, err := domain.NewCollectionInput(name, kind)
	if err != nil {
		return domain.Collection{}, err
	}
	return s.repo.Update(ctx, userID, id, collection)
}

func (s *CollectionService) Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	return s.repo.Delete(ctx, userID, id)
}
