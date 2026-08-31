package application

import (
	"context"
	"time"
	"uuid"
)

type FinishWorkoutCommand struct {
	WorkoutID uuid.UUID
}

type FinishWorkoutUseCase struct {
	workoutRepo     WorkoutRepository
	workoutViewRepo WorkoutViewRepository
	publisher       EventPublisher
}

func NewFinishWorkoutUseCase(
	workoutRepo WorkoutRepository,
	workoutViewRepo WorkoutViewRepository,
	publisher EventPublisher,
) *FinishWorkoutUseCase {
	return &FinishWorkoutUseCase{
		workoutRepo:     workoutRepo,
		workoutViewRepo: workoutViewRepo,
		publisher:       publisher,
	}
}

func (uc *FinishWorkoutUseCase) Execute(
	ctx context.Context,
	cmd FinishWorkoutCommand,
) (*WorkoutView, error) {
	workout, err := uc.workoutRepo.Get(ctx, cmd.WorkoutID)
	if err != nil {
		return nil, err
	}

	if err = workout.Finish(time.Now()); err != nil {
		return nil, err
	}

	events := workout.PendingEvents()

	if err = uc.workoutRepo.Save(ctx, workout); err != nil {
		return nil, err
	}
	if err := uc.publisher.Publish(ctx, events); err != nil {
		return nil, err
	}

	return uc.workoutViewRepo.Get(ctx, workout.ID)
}
