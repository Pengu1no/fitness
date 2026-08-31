package application

import (
	"context"
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/training/domain"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type StartWorkoutCommand struct{}

type StartWorkoutUseCase struct {
	workoutRepo     WorkoutRepository
	workoutViewRepo WorkoutViewRepository
	publisher       EventPublisher
}

func NewStartWorkoutUseCase(
	workoutRepo WorkoutRepository,
	workoutViewRepo WorkoutViewRepository,
	publisher EventPublisher,
) *StartWorkoutUseCase {
	return &StartWorkoutUseCase{
		workoutRepo:     workoutRepo,
		workoutViewRepo: workoutViewRepo,
		publisher:       publisher,
	}
}

func (uc *StartWorkoutUseCase) Execute(
	ctx context.Context,
	cmd StartWorkoutCommand,
) (*WorkoutView, error) {
	workoutID := uuid.NewV7()

	ctx, span := otel.Tracer("fitness/training").Start(
		ctx,
		"StartWorkout",
	)
	span.SetAttributes(
		attribute.String("workout.id", workoutID.String()),
	)
	defer span.End()

	workout := domain.NewWorkout(workoutID, time.Now())
	events := workout.PendingEvents()

	if err := uc.workoutRepo.Save(ctx, workout); err != nil {
		return nil, err
	}
	if err := uc.publisher.Publish(ctx, events); err != nil {
		return nil, err
	}

	return uc.workoutViewRepo.Get(ctx, workoutID)
}
