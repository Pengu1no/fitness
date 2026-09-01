package application

import (
	"context"

	"github.com/Pengu1no/fitness/internal/training/domain"
)

type WorkoutProjection struct {
	viewRepo WorkoutViewRepository
}

func NewWorkoutProjection(viewRepo WorkoutViewRepository) *WorkoutProjection {
	return &WorkoutProjection{
		viewRepo: viewRepo,
	}
}

func (p *WorkoutProjection) Handle(
	ctx context.Context,
	event domain.Event,
) error {
	switch e := event.(type) {
	case domain.WorkoutStarted:
		return p.handleWorkoutStarted(ctx, e)
	case domain.SetCompleted:
		return p.handleSetCompleted(ctx, e)
	case domain.SetCorrected:
		return p.handleSetCorrected(ctx, e)
	case domain.WorkoutFinished:
		return p.handleWorkoutFinished(ctx, e)

	default:
		return nil
	}
}

func (p *WorkoutProjection) handleWorkoutStarted(
	ctx context.Context,
	event domain.WorkoutStarted,
) error {
	return p.viewRepo.Create(ctx, WorkoutView{
		ID:        event.WorkoutID,
		StartedAt: event.OccurredAt(),
		Sets:      make([]SetView, 0),
	})
}

func (p *WorkoutProjection) handleSetCompleted(
	ctx context.Context,
	event domain.SetCompleted,
) error {
	return p.viewRepo.AddSet(ctx, event.WorkoutID, SetView{
		ID:          event.Set.ID,
		ExerciseID:  event.Set.ExerciseID,
		Repetitions: event.Set.Repetitions,
		LoadKilos:   event.Set.LoadKilos,
		RIR:         event.Set.RIR,
		CompletedAt: event.Set.CompletedAt,
	})
}

func (p *WorkoutProjection) handleWorkoutFinished(
	ctx context.Context,
	event domain.WorkoutFinished,
) error {
	return p.viewRepo.Finish(ctx, event.WorkoutID, event.OccurredAt())
}

func (p *WorkoutProjection) handleSetCorrected(
	ctx context.Context,
	event domain.SetCorrected,
) error {
	return p.viewRepo.CorrectSet(ctx, event.WorkoutID, event.SetID, event.Changes)
}
