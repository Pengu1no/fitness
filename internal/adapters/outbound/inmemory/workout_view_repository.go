package inmemory

import (
	"context"
	"fmt"
	"sync"
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/training/application"
	"github.com/Pengu1no/fitness/internal/training/domain"
	"go.opentelemetry.io/otel"
)

type WorkoutViewRepository struct {
	mu    sync.RWMutex
	views map[uuid.UUID]*application.WorkoutView
}

func NewWorkoutViewRepository() *WorkoutViewRepository {
	return &WorkoutViewRepository{
		views: make(map[uuid.UUID]*application.WorkoutView),
	}
}

func (r *WorkoutViewRepository) Create(ctx context.Context, view application.WorkoutView) error {
	ctx, span := otel.Tracer("fitness/workout_view_repository").Start(
		ctx,
		"WorkoutViewRepository.Create",
	)
	defer span.End()

	r.mu.Lock()
	defer r.mu.Unlock()

	r.views[view.ID] = &view

	return nil
}

func (r *WorkoutViewRepository) AddSet(ctx context.Context, workoutID uuid.UUID, set application.SetView) error {
	ctx, span := otel.Tracer("fitness/workout_view_repository").Start(
		ctx,
		"WorkoutViewRepository.AddSet",
	)
	defer span.End()

	r.mu.Lock()
	defer r.mu.Unlock()

	view, ok := r.views[workoutID]
	if !ok {
		return fmt.Errorf("workout view %s not found", workoutID.String())
	}

	view.Sets = append(view.Sets, set)
	r.views[workoutID] = view

	return nil
}

func (r *WorkoutViewRepository) Finish(ctx context.Context, workoutID uuid.UUID, finishedAt time.Time) error {
	ctx, span := otel.Tracer("fitness/workout_view_repository").Start(
		ctx,
		"WorkoutViewRepository.Finish",
	)
	defer span.End()

	r.mu.Lock()
	defer r.mu.Unlock()

	view, ok := r.views[workoutID]
	if !ok {
		return fmt.Errorf("workout view %s not found", workoutID.String())
	}

	view.FinishedAt = &finishedAt

	r.views[workoutID] = view

	return nil
}

func (r *WorkoutViewRepository) CorrectSet(ctx context.Context, workoutID uuid.UUID, setID uuid.UUID, changes domain.SetCorrections) error {
	ctx, span := otel.Tracer("fitness/workout_view_repository").Start(
		ctx,
		"WorkoutViewRepository.CorrectSet",
	)
	defer span.End()

	r.mu.Lock()
	defer r.mu.Unlock()

	view, ok := r.views[workoutID]
	if !ok {
		return fmt.Errorf("workout view %s not found", workoutID.String())
	}

	for i := range view.Sets {
		if view.Sets[i].ID != setID {
			continue
		}

		view.Sets[i].ExerciseID = changes.ExerciseID.GetOrFallback(view.Sets[i].ExerciseID)
		view.Sets[i].Repetitions = changes.Repetitions.GetOrFallback(view.Sets[i].Repetitions)
		view.Sets[i].LoadKilos = changes.Load.GetOrFallback(view.Sets[i].LoadKilos)
		view.Sets[i].RIR = changes.RIR.GetOrFallback(view.Sets[i].RIR)

		break
	}

	r.views[workoutID] = view

	return nil
}

func (r *WorkoutViewRepository) Get(ctx context.Context, id uuid.UUID) (*application.WorkoutView, error) {
	ctx, span := otel.Tracer("fitness/workout_view_repository").Start(
		ctx,
		"WorkoutViewRepository.Get",
	)
	defer span.End()

	r.mu.RLock()
	defer r.mu.RUnlock()

	view, ok := r.views[id]
	if !ok {
		return nil, fmt.Errorf("workout view %s not found", id.String())
	}

	return view, nil
}
