package inmemory

import (
	"context"
	"fmt"
	"sync"
	"uuid"

	"github.com/Pengu1no/fitness/internal/training/domain"
	"go.opentelemetry.io/otel"
)

type WorkoutRepository struct {
	mu     sync.RWMutex
	events map[uuid.UUID][]domain.Event
}

func NewWorkoutRepository() *WorkoutRepository {
	return &WorkoutRepository{
		events: make(map[uuid.UUID][]domain.Event),
	}
}

func (r *WorkoutRepository) Get(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Workout, error) {
	ctx, span := otel.Tracer("fitness/workout_repository").Start(
		ctx,
		"WorkoutRepository.Get",
	)
	defer span.End()

	r.mu.RLock()
	defer r.mu.RUnlock()

	events, ok := r.events[id]
	if !ok {
		return nil, fmt.Errorf("workout %s not found", id.String())
	}

	workout := domain.NewEmptyWorkout(id)
	for _, event := range events {
		workout.Apply(event)
	}

	return workout, nil
}

func (r *WorkoutRepository) Save(
	ctx context.Context,
	workout *domain.Workout,
) error {
	ctx, span := otel.Tracer("fitness/workout_repository").Start(
		ctx,
		"WorkoutRepository.Save",
	)
	defer span.End()

	r.mu.Lock()
	defer r.mu.Unlock()

	r.events[workout.ID] = append(
		r.events[workout.ID],
		workout.PendingEvents()...,
	)

	workout.ClearPendingEvents()

	return nil
}
