package postgres

import (
    "context"
    "crypto/sha256"
    "encoding/json"

    "github.com/google/uuid"
    domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

func (r *WordRepo) Sync(ctx context.Context, userID uuid.UUID, op domain.SyncCommand, ) error {

    raw, err := json.Marshal(op)
    if err != nil {
        return err
    }

    digest := sha256.Sum256(raw)

    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }

    defer func() {
        _ = tx.Rollback(ctx)
    }()

    tag, err := tx.Exec(
        ctx,
        `INSERT INTO word_sync_receipts
            (user_id, operation_id, request_hash)
         VALUES ($1, $2, $3)
         ON CONFLICT (user_id, operation_id)
         DO NOTHING`,
        userID,
        op.OperationID,
        digest[:],
    )

    if err != nil {
        return err
    }

    if tag.RowsAffected() == 0 {
        var same bool

        err = tx.QueryRow(
            ctx,
            `SELECT request_hash = $3
             FROM word_sync_receipts
             WHERE user_id = $1
               AND operation_id = $2`,
            userID,
            op.OperationID,
            digest[:],
        ).Scan(&same)

        if err != nil {
            return err
        }

        if !same {
            return domain.ErrReusedOperation
        }

        return tx.Commit(ctx)
    }

    w := op.Input

    switch op.Action {

    case "create":

        tag, err = tx.Exec(
            ctx,
            `INSERT INTO words (
                id,
                user_id,
                en,
                ru,
                info,
                level,
                collection_id,
                is_favorite
            )
            VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
            ON CONFLICT (id) DO NOTHING`,
            op.WordID,
            userID,
            w.EN,
            w.RU,
            w.Info,
            w.Level,
            w.CollectionID,
            op.Favorite,
        )

    case "update":

        tag, err = tx.Exec(
            ctx,
            `UPDATE words
             SET en = $3,
                 ru = $4,
                 info = $5,
                 level = $6,
                 collection_id = $7,
                 is_favorite = $8
             WHERE id = $1
               AND user_id = $2
               AND version = $9`,
            op.WordID,
            userID,
            w.EN,
            w.RU,
            w.Info,
            w.Level,
            w.CollectionID,
            op.Favorite,
            op.BaseVersion,
        )

    case "delete":

        tag, err = tx.Exec(
            ctx,
            `DELETE FROM words
             WHERE id = $1
               AND user_id = $2
               AND version = $3`,
            op.WordID,
            userID,
            op.BaseVersion,
        )

    default:

        return &domain.ValidationError{
            Fields: map[string]string{
                "action": "invalid",
            },
        }
    }

    if isForeignKeyViolation(err) {
        return domain.ErrCollectionNotFound
    }

    if err != nil {
        return err
    }

    if tag.RowsAffected() != 1 {
        return domain.ErrStaleWord
    }

    return tx.Commit(ctx)
}