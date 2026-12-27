package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

type WordService interface {
	Sync(ctx context.Context,userID uuid.UUID,op domain.SyncCommand,
) error
	Create(ctx context.Context, userID uuid.UUID, en, ru, info, level string, collectionID *uuid.UUID) (domain.Word, error)
	Update(ctx context.Context, userID uuid.UUID, id uuid.UUID, en, ru, info, level string, collectionID *uuid.UUID) (domain.Word, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.Word, error)
	Import(ctx context.Context, userID uuid.UUID, raw []domain.RawImportItem, skipDuplicates bool) (domain.ImportResult, error)
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
	Get(ctx context.Context, userID uuid.UUID, id uuid.UUID) (domain.Word, error)
	SetFavorite(ctx context.Context, userID uuid.UUID, id uuid.UUID, isFavorite bool) (domain.Word, error)
}

type WordHandler struct {
	words WordService
	log   *slog.Logger
}

func NewWordHandler(words WordService, log *slog.Logger) *WordHandler {
	return &WordHandler{words: words, log: log}
}

func (h *WordHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	word, err := h.words.Get(c.Request.Context(), currentUserID(c), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(200, toWordResponse(word))
}

func (h *WordHandler) List(c *gin.Context) {
	words, err := h.words.List(c.Request.Context(), currentUserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	if words == nil {
		words = []domain.Word{}
	}
	c.JSON(http.StatusOK, toWordResponses(words))
}

func (h *WordHandler) Create(c *gin.Context) {
	var wordInput WordRequest
	if !bindJSON(c, &wordInput) {
		return
	}
	word, err := h.words.Create(c.Request.Context(), currentUserID(c), wordInput.EN, wordInput.RU, wordInput.Info, wordInput.Level, wordInput.CollectionID)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toWordResponse(word))
}

func (h *WordHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var wordInput WordRequest
	if !bindJSON(c, &wordInput) {
		return
	}
	word, err := h.words.Update(c.Request.Context(), currentUserID(c), id, wordInput.EN, wordInput.RU, wordInput.Info, wordInput.Level, wordInput.CollectionID)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toWordResponse(word))
}

func (h *WordHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.words.Delete(c.Request.Context(), currentUserID(c), id); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(dst); err != nil {
		errorJSON(c, http.StatusBadRequest, "bad_json", "invalid JSON body")
		return false
	}
	return true
}

func parseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorJSON(c, http.StatusBadRequest, "invalid_id", "invalid word id")
		return uuid.Nil, false
	}
	return id, true
}

func (h *WordHandler) fail(c *gin.Context, err error) {
	var ve *domain.ValidationError
	switch {
	case errors.As(err, &ve):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{
			"code":    "validation",
			"message": "invalid data",
			"fields":  ve.Fields,
		}})
	case errors.Is(err, domain.ErrNotFound):
		errorJSON(c, http.StatusNotFound, "not_found", "word not found")

	case errors.Is(err, domain.ErrCollectionNotFound):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{
			"code":    "validation",
			"message": "invalid data",
			"fields":  map[string]string{"collection_id": "not found"},
		}})
	case errors.Is(err, domain.ErrCollectionExists):
		errorJSON(c, http.StatusConflict, "collection_exists", "Коллекция с таким названием уже есть")

	default:
		h.log.Error("internal error", "err", err)
		errorJSON(c, http.StatusInternalServerError, "internal", "internal error")
	}
}

func errorJSON(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

// handler for making the word favo
func (h *WordHandler) SetFavorite(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in FavoriteRequest
	if !bindJSON(c, &in) {
		return
	}
	if in.IsFavorite == nil {
		errorJSON(c, http.StatusBadRequest, "bad_json", "is_favorite is required")
		return
	}
	word, err := h.words.SetFavorite(c.Request.Context(), currentUserID(c), id, *in.IsFavorite)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toWordResponse(word))
}
