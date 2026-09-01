package inmemory

import (
	"context"
	"sync"
	"uuid"

	"github.com/Pengu1no/fitness/internal/training/application"
)

type DeduplicationStore struct {
	mu       sync.Mutex
	commands map[uuid.UUID]application.DeduplicationStatus
}

func NewDeduplicationStore() *DeduplicationStore {
	return &DeduplicationStore{
		commands: make(map[uuid.UUID]application.DeduplicationStatus),
	}
}

func (s *DeduplicationStore) TryAcquire(ctx context.Context, commandID uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.commands[commandID]
	if exists {
		return application.ErrDeduplicationCommandAlreadyExists
	}

	s.commands[commandID] = application.DeduplicationStatusProcessing

	return nil
}

func (s *DeduplicationStore) Complete(ctx context.Context, commandID uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	record, exists := s.commands[commandID]
	if !exists {
		return application.ErrDeduplicationCommandNotFound
	}
	if record != application.DeduplicationStatusProcessing {
		return application.ErrDeduplicationCommandNotProcessing
	}
	s.commands[commandID] = application.DeduplicationStatusCompleted
	return nil
}

func (s *DeduplicationStore) Fail(ctx context.Context, commandID uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	record, exists := s.commands[commandID]
	if !exists {
		return application.ErrDeduplicationCommandNotFound
	}
	if record != application.DeduplicationStatusProcessing {
		return application.ErrDeduplicationCommandNotProcessing
	}
	s.commands[commandID] = application.DeduplicationStatusFailed
	return nil
}
