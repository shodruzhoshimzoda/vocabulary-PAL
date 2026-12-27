package handler

import (
    "errors"
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"

    domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

type SyncRequest struct {
    OperationID uuid.UUID `json:"operation_id"`
    WordID      uuid.UUID `json:"word_id"`
    BaseVersion int64     `json:"base_version"`
    Action      string    `json:"action"`

    Word *struct {
        WordRequest

        Favorite *bool `json:"is_favorite"`
    } `json:"word"`
}

func (h *WordHandler) Sync(c *gin.Context) {

    var in SyncRequest

    if !bindJSON(c, &in) {
        return
    }
    op := domain.SyncCommand{
        OperationID: in.OperationID,
        WordID:      in.WordID,
        Action:      in.Action,
        BaseVersion: in.BaseVersion,
    }
    if op.Action != "delete" {
    	if in.Word == nil || in.Word.Favorite == nil {

            errorJSON(
                c,
                http.StatusUnprocessableEntity,
                "validation",
                "a full word and is_favorite are required",
            )

            return
        }
        w := in.Word
        op.Input = domain.WordInput{
            EN:           w.EN,
            RU:           w.RU,
            Info:         w.Info,
            Level:        domain.Level(w.Level),
            CollectionID: w.CollectionID,
        }

        op.Favorite = *w.Favorite

    } else if in.Word != nil {
        errorJSON(
            c,
            http.StatusUnprocessableEntity,
            "validation",
            "delete does not take a word",
        )
        return
    }
    err := h.words.Sync(
        c.Request.Context(),
        currentUserID(c),
        op,
    )

	 switch {

    case errors.Is(err, domain.ErrStaleWord):

        errorJSON(
            c,
            http.StatusConflict,
            "word_changed",
            "Refresh and review this word.",
        )

    case errors.Is(err, domain.ErrReusedOperation):

        errorJSON(
            c,
            http.StatusConflict,
            "operation_reused",
            "Operation ID already used.",
        )

    case err != nil:

        h.fail(c, err)

    default:

        c.JSON(http.StatusOK, gin.H{
            "operation_id": op.OperationID,
            "word_id":      op.WordID,
        })
    }
}