package application

import (
	"context"
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/training/domain"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type CompleteSetCommand struct {
	CommandID   uuid.UUID
	UserID      uuid.UUID
	WorkoutID   uuid.UUID
	ExerciseID  uuid.UUID
	Repetitions int
	Load        domain.Weight
	RIR         *int
}

type CompleteSetUseCase struct {
	workouts WorkoutRepository
	clock    func() time.Time
}

func NewCompleteSetUseCase(
	workouts WorkoutRepository,
) *CompleteSetUseCase {
	return &CompleteSetUseCase{
		workouts: workouts,
		clock:    time.Now,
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

	err = workout.CompleteSet(
		uuid.NewV7(),
		cmd.ExerciseID,
		cmd.Repetitions,
		cmd.Load,
		cmd.RIR,
		uc.clock(),
	)

	if err != nil {
		return err
	}

	return uc.workouts.Save(ctx, workout)
}
