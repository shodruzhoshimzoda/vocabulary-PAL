package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

type ExplainService interface {
	Explain(ctx context.Context, en, ru string) (domain.Explanation, error)
}

type ExplainHandler struct {
	explain ExplainService
	log     *slog.Logger
}

func NewExplainHandler(explain ExplainService, log *slog.Logger) *ExplainHandler {
	return &ExplainHandler{explain: explain, log: log}
}

// ExplainRequest - body of POST /api/ai/explain. ru is optional.
type ExplainRequest struct {
	EN string `json:"en"`
	RU string `json:"ru"`
}

// ExplainResponse - AI answer: translation and explanation in Russian, examples in English.
type ExplainResponse struct {
	Translation string   `json:"translation"`
	Explanation string   `json:"explanation"`
	Examples    []string `json:"examples"`
	Level       string   `json:"level"`
}

func toExplainResponse(e domain.Explanation) ExplainResponse {
	return ExplainResponse{
		Translation: e.Translation,
		Explanation: e.Explanation,
		Examples:    e.Examples,
		Level:       string(e.Level),
	}
}

func (h *ExplainHandler) Explain(c *gin.Context) {
	var in ExplainRequest
	if !bindJSON(c, &in) {
		return
	}

	result, err := h.explain.Explain(c.Request.Context(), in.EN, in.RU)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toExplainResponse(result))
}

func (h *ExplainHandler) fail(c *gin.Context, err error) {
	var ve *domain.ValidationError
	switch {
	case errors.As(err, &ve):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": gin.H{
			"code":    "validation",
			"message": "invalid data",
			"fields":  ve.Fields,
		}})
	case errors.Is(err, domain.ErrAINotConfigured):
		errorJSON(c, http.StatusServiceUnavailable, "ai_not_configured", "AI не настроен: задай GEMINI_API_KEY в .env бэкенда")
	case errors.Is(err, domain.ErrAIRateLimited):
		errorJSON(c, http.StatusTooManyRequests, "ai_rate_limited", "Лимит запросов к AI исчерпан, попробуй позже")
	case errors.Is(err, domain.ErrAIUnavailable), errors.Is(err, domain.ErrAIBadResponse):
		h.log.Error("ai error", "err", err)
		errorJSON(c, http.StatusBadGateway, "ai_unavailable", "AI сейчас недоступен или ответил неверно, попробуй ещё раз")
	default:
		h.log.Error("internal error", "err", err)
		errorJSON(c, http.StatusInternalServerError, "internal", "internal error")
	}
}