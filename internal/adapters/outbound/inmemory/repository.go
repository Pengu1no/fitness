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
	mu       sync.RWMutex
	workouts map[uuid.UUID]*domain.Workout
}

func NewWorkoutRepository() *WorkoutRepository {
	return &WorkoutRepository{
		workouts: make(map[uuid.UUID]*domain.Workout),
	}
}

func (r *WorkoutRepository) Get(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Workout, error) {
	ctx, span := otel.Tracer("fitness/repository").Start(
		ctx,
		"WorkoutRepository.Get",
	)
	defer span.End()

	r.mu.RLock()
	defer r.mu.RUnlock()

	workout, ok := r.workouts[id]
	if !ok {
		return nil, fmt.Errorf("workout %s not found", id.String())
	}

	return workout, nil
}

func (r *WorkoutRepository) Save(
	ctx context.Context,
	workout *domain.Workout,
) error {
	ctx, span := otel.Tracer("fitness/repository").Start(
		ctx,
		"WorkoutRepository.Save",
	)
	defer span.End()

	r.mu.Lock()
	defer r.mu.Unlock()

	r.workouts[workout.ID] = workout

	return nil
}
