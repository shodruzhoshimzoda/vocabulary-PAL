package service

import (
    "context"

    "github.com/google/uuid"
    domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

func (w *WordService) Sync(ctx context.Context,userID uuid.UUID,op domain.SyncCommand,) error {

    fields := map[string]string{}

    if op.OperationID == uuid.Nil {
        fields["operation_id"] = "required"
    }

    if op.WordID == uuid.Nil {
        fields["word_id"] = "required"
    }

    switch op.Action {

    case "create":

        if op.BaseVersion != 0 {
            fields["base_version"] = "expected zero"
        }

    case "update", "delete":

        if op.BaseVersion <= 0 {
            fields["base_version"] = "required"
        }

    default:
        fields["action"] = "invalid"
    }

    if len(fields) > 0 {
        return &domain.ValidationError{
            Fields: fields,
        }
    }

    if op.Action != "delete" {

        in, err := domain.NewWordInput(
            op.Input.EN,
            op.Input.RU,
            op.Input.Info,
            string(op.Input.Level),
        )

        if err != nil {
            return err
        }

        in.CollectionID = op.Input.CollectionID

        op.Input = in
    }

    return w.repo.Sync(ctx, userID, op)
}