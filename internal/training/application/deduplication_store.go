package application

import (
	"context"
	"errors"
	"uuid"
)

type DeduplicationStatus int

const (
	DeduplicationStatusProcessing DeduplicationStatus = iota
	DeduplicationStatusCompleted
	DeduplicationStatusFailed
)

var (
	ErrDeduplicationCommandNotFound      = errors.New("deduplication: command not found")
	ErrDeduplicationCommandAlreadyExists = errors.New("deduplication: command already exists")
	ErrDeduplicationCommandNotProcessing = errors.New("deduplication: command is not processing")
)

type DeduplicationStore interface {
	TryAcquire(ctx context.Context, commandID uuid.UUID) error
	Complete(ctx context.Context, commandID uuid.UUID) error
	Fail(ctx context.Context, commandID uuid.UUID) error
}
