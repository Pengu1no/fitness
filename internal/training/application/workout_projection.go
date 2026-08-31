package application

import (
	"context"

	"github.com/Pengu1no/fitness/internal/training/domain"
)

type WorkoutProjection struct {
	views WorkoutViewRepository
}

func NewWorkoutProjection(views WorkoutViewRepository) *WorkoutProjection {
	return &WorkoutProjection{
		views: views,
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
	view := &WorkoutView{
		ID:        event.WorkoutID,
		StartedAt: event.OccurredAt(),
		Sets:      make([]SetView, 0),
	}

	return p.views.Save(
		ctx,
		view,
	)
}

func (p *WorkoutProjection) handleSetCompleted(
	ctx context.Context,
	event domain.SetCompleted,
) error {
	view, err := p.views.Get(
		ctx,
		event.WorkoutID,
	)
	if err != nil {
		return err
	}

	view.Sets = append(view.Sets, SetView{
		ID:          event.Set.ID,
		ExerciseID:  event.Set.ExerciseID,
		Repetitions: event.Set.Repetitions,
		LoadKilos:   event.Set.LoadKilos,
		RIR:         event.Set.RIR,
		CompletedAt: event.Set.CompletedAt,
	})

	return p.views.Save(ctx, view)
}

func (p *WorkoutProjection) handleWorkoutFinished(
	ctx context.Context,
	event domain.WorkoutFinished,
) error {
	view, err := p.views.Get(
		ctx,
		event.WorkoutID,
	)
	if err != nil {
		return err
	}

	finishedAt := event.OccurredAt()
	view.FinishedAt = &finishedAt

	return p.views.Save(ctx, view)
}

func (p *WorkoutProjection) handleSetCorrected(
	ctx context.Context,
	event domain.SetCorrected,
) error {
	view, err := p.views.Get(
		ctx,
		event.WorkoutID,
	)
	if err != nil {
		return err
	}

	for i := range view.Sets {
		if view.Sets[i].ID != event.SetID {
			continue
		}

		view.Sets[i].ExerciseID = event.Changes.ExerciseID.GetOrFallback(view.Sets[i].ExerciseID)
		view.Sets[i].Repetitions = event.Changes.Repetitions.GetOrFallback(view.Sets[i].Repetitions)
		view.Sets[i].LoadKilos = event.Changes.Load.GetOrFallback(view.Sets[i].LoadKilos)
		view.Sets[i].RIR = event.Changes.RIR.GetOrFallback(view.Sets[i].RIR)

		break
	}

	return p.views.Save(ctx, view)
}
