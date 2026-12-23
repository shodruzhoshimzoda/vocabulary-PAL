package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

type CollectionService interface {
	Create(ctx context.Context, userId uuid.UUID, name, kind string) (domain.Collection, error)
	List(ctx context.Context, userId uuid.UUID) ([]domain.Collection, error)
	Update(ctx context.Context, userId uuid.UUID, id uuid.UUID, name, kind string) (domain.Collection, error)
	Delete(ctx context.Context, userId uuid.UUID, id uuid.UUID) error
}

type CollectionHandler struct {
	collections CollectionService
	log         *slog.Logger
}

func NewCollectionHandler(collections CollectionService, log *slog.Logger) *CollectionHandler {
	return &CollectionHandler{collections: collections, log: log}
}

// CollectionRequest - body of POST /api/collections and PUT /api/collections/:id.
type CollectionRequest struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type CollectionResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toCollectionResponse(c domain.Collection) CollectionResponse {
	return CollectionResponse{
		ID:        c.ID,
		Name:      c.Name,
		Kind:      string(c.Kind),
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func (h *CollectionHandler) List(c *gin.Context) {
	collections, err := h.collections.List(c.Request.Context(), currentUserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}

	outColection := make([]CollectionResponse, 0, len(collections))
	for _, collection := range collections {
		outColection = append(outColection, toCollectionResponse(collection))
	}
	c.JSON(http.StatusOK, outColection)
}

func (h *CollectionHandler) Create(c *gin.Context) {
	var collectionInput CollectionRequest
	if !bindJSON(c, &collectionInput) {
		return
	}

	collection, err := h.collections.Create(c.Request.Context(), currentUserID(c), collectionInput.Name, collectionInput.Kind)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toCollectionResponse(collection))
}

func (h *CollectionHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var collectionInput CollectionRequest
	if !bindJSON(c, &collectionInput) {
		return
	}

	collection, err := h.collections.Update(c.Request.Context(), currentUserID(c), id, collectionInput.Name, collectionInput.Kind)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toCollectionResponse(collection))
}

func (h *CollectionHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.collections.Delete(c.Request.Context(), currentUserID(c), id); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *CollectionHandler) fail(c *gin.Context, err error) {
	var ve *domain.ValidationError
	switch {
	case errors.As(err, &ve):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{
			"code":    "validation",
			"message": "invalid data",
			"fields":  ve.Fields,
		}})
	case errors.Is(err, domain.ErrCollectionNotFound):
		errorJSON(c, http.StatusNotFound, "collection_not_found", "collection not found")
	case errors.Is(err, domain.ErrCollectionExists):
		errorJSON(c, http.StatusConflict, "collection_exists", "collection with this name already exists")
	default:
		h.log.Error("internal error", "err", err)
		errorJSON(c, http.StatusInternalServerError, "internal", "internal error")
	}
}
