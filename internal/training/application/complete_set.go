package application

import (
	"context"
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
	workouts  WorkoutRepository
	publisher EventPublisher
	clock     func() time.Time
}

func NewCompleteSetUseCase(
	workouts WorkoutRepository,
	publisher EventPublisher,
) *CompleteSetUseCase {
	return &CompleteSetUseCase{
		workouts:  workouts,
		publisher: publisher,
		clock:     time.Now,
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

	workout, err := uc.workouts.Get(ctx, cmd.WorkoutID)
	if err != nil {
		return err
	}

	if err := workout.CompleteSet(
		uuid.NewV7(),
		cmd.ExerciseID,
		cmd.Repetitions,
		cmd.Load,
		cmd.RIR,
		uc.clock(),
	); err != nil {
		return err
	}

	events := workout.PendingEvents()

	if err := uc.workouts.Save(ctx, workout); err != nil {
		return err
	}

	return uc.publisher.Publish(ctx, events)
}
