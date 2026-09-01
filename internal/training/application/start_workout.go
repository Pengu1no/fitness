package application

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/training/domain"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type StartWorkoutCommand struct {
	CommandID uuid.UUID
}

type StartWorkoutUseCase struct {
	workoutRepo     WorkoutRepository
	workoutViewRepo WorkoutViewRepository
	publisher       EventPublisher
	deduplication   DeduplicationStore
}

func NewStartWorkoutUseCase(
	workoutRepo WorkoutRepository,
	workoutViewRepo WorkoutViewRepository,
	publisher EventPublisher,
	deduplication DeduplicationStore,
) *StartWorkoutUseCase {
	return &StartWorkoutUseCase{
		workoutRepo:     workoutRepo,
		workoutViewRepo: workoutViewRepo,
		publisher:       publisher,
		deduplication:   deduplication,
	}
}

func (uc *StartWorkoutUseCase) Execute(
	ctx context.Context,
	cmd StartWorkoutCommand,
) (*WorkoutView, error) {

	ctx, span := otel.Tracer("fitness/training").Start(
		ctx,
		"StartWorkout",
	)
	span.SetAttributes(
		attribute.String("command.id", cmd.CommandID.String()),
	)
	defer span.End()

	if err := uc.deduplication.TryAcquire(ctx, cmd.CommandID); err != nil {
		return nil, err
	}

	workoutID := uuid.NewV7()

	workout := domain.NewWorkout(workoutID, time.Now())
	events := workout.PendingEvents()

	if err := uc.workoutRepo.Save(ctx, workout); err != nil {
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		return nil, errors.Join(err, e)
	}
	if err := uc.publisher.Publish(ctx, events); err != nil {
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		return nil, errors.Join(err, e)
	}

	if err := uc.deduplication.Complete(ctx, cmd.CommandID); err != nil {
		return nil, err
	}

	return uc.workoutViewRepo.Get(ctx, workoutID)
}
