package application

import (
	"context"
	"errors"
	"time"
	"uuid"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type CompleteSetCommand struct {
	CommandID   uuid.UUID
	UserID      uuid.UUID
	WorkoutID   uuid.UUID
	ExerciseID  uuid.UUID
	Repetitions int
	Load        float64
	RIR         *int
}

type CompleteSetUseCase struct {
	workouts      WorkoutRepository
	publisher     EventPublisher
	deduplication DeduplicationStore
	clock         func() time.Time
}

func NewCompleteSetUseCase(
	workouts WorkoutRepository,
	publisher EventPublisher,
	deduplication DeduplicationStore,
) *CompleteSetUseCase {
	return &CompleteSetUseCase{
		workouts:      workouts,
		publisher:     publisher,
		deduplication: deduplication,
		clock:         time.Now,
	}
}

func (uc *CompleteSetUseCase) Execute(
	ctx context.Context,
	cmd CompleteSetCommand,
) error {
	ctx, span := otel.Tracer("fitness/training").Start(
		ctx,
		"CompleteSet",
	)
	span.SetAttributes(
		attribute.String("workout.id", cmd.WorkoutID.String()),
		attribute.String("exercise.id", cmd.ExerciseID.String()),
		attribute.Int("repetitions", cmd.Repetitions),
	)
	defer span.End()

	if err := uc.deduplication.TryAcquire(ctx, cmd.CommandID); err != nil {
		return err
	}

	workout, err := uc.workouts.Get(ctx, cmd.WorkoutID)
	if err != nil {
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		return errors.Join(err, e)
	}

	if err := workout.CompleteSet(
		uuid.NewV7(),
		cmd.ExerciseID,
		cmd.Repetitions,
		cmd.Load,
		cmd.RIR,
		uc.clock(),
	); err != nil {
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		return errors.Join(err, e)
	}

	events := workout.PendingEvents()

	if err := uc.workouts.Save(ctx, workout); err != nil {
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		return errors.Join(err, e)
	}

	if err := uc.publisher.Publish(ctx, events); err != nil {
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		return errors.Join(err, e)
	}

	return uc.deduplication.Complete(ctx, cmd.CommandID)
}
