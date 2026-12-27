package domain

import (
    "errors"

    "github.com/google/uuid"
)

var (
    ErrStaleWord = errors.New(
        "word changed or removed",
    )

    ErrReusedOperation = errors.New(
        "operation id already used with different input",
    )
)

type SyncCommand struct {
    OperationID uuid.UUID
    WordID      uuid.UUID
    Action      string
    BaseVersion int64
    Input       WordInput
    Favorite    bool
}