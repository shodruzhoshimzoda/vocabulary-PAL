package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

const maxImportBody = 8 << 20 // 8 МБ

// ImportItemRequest - one word of the import file.
type ImportItemRequest struct {
	EN             string `json:"en"`
	RU             string `json:"ru"`
	Info           string `json:"info"`
	Level          string `json:"level"`
	Collection     string `json:"collection"`
	CollectionKind string `json:"collection_kind"`
	IsFavorite     bool   `json:"is_favorite"`
}

// ImportRequest - body of POST /api/words/import.
type ImportRequest struct {
	Words      []ImportItemRequest `json:"words"`
	Duplicates string              `json:"duplicates"` // "skip" (by default) or "add"
}

type ImportFailureResponse struct {
	Index  int               `json:"index"`
	EN     string            `json:"en"`
	Fields map[string]string `json:"fields"`
}

type ImportResponse struct {
	Created            int                     `json:"created"`
	Skipped            int                     `json:"skipped"`
	CollectionsCreated int                     `json:"collections_created"`
	Failed             []ImportFailureResponse `json:"failed"`
}

func toImportResponse(r domain.ImportResult) ImportResponse {
	resp := ImportResponse{
		Created:            r.Created,
		Skipped:            r.Skipped,
		CollectionsCreated: r.CollectionsCreated,
		Failed:             make([]ImportFailureResponse, 0, len(r.Failed)),
	}
	for _, f := range r.Failed {
		resp.Failed = append(resp.Failed, ImportFailureResponse{Index: f.Index, EN: f.EN, Fields: f.Fields})
	}
	return resp
}

func (h *WordHandler) Import(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBody)

	var req ImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorJSON(c, http.StatusBadRequest, "bad_json", "invalid JSON body")
		return
	}

	mode := strings.ToLower(strings.TrimSpace(req.Duplicates))
	if mode != "" && mode != "skip" && mode != "add" {
		h.fail(c, &domain.ValidationError{Fields: map[string]string{"duplicates": "invalid"}})
		return
	}

	raw := make([]domain.RawImportItem, 0, len(req.Words))
	for _, w := range req.Words {
		raw = append(raw, domain.RawImportItem{
			EN: w.EN, RU: w.RU, Info: w.Info, Level: w.Level,
			Collection: w.Collection, CollectionKind: w.CollectionKind, IsFavorite: w.IsFavorite,
		})
	}

	result, err := h.words.Import(c.Request.Context(), currentUserID(c), raw, mode != "add")
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toImportResponse(result))
}