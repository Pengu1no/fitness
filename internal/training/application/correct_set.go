package application

import (
	"context"
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/util"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type RirValue struct {
	Value *int
}

type CorrectSetCommand struct {
	CommandID uuid.UUID
	WorkoutID uuid.UUID
	SetID     uuid.UUID

	ExerciseID  util.Optional[uuid.UUID]
	Repetitions util.Optional[int]
	Load        util.Optional[float64]
	RIR         util.Optional[*int]
}

type CorrectSetUseCase struct {
	workoutRepo     WorkoutRepository
	workoutViewRepo WorkoutViewRepository
	publisher       EventPublisher

	clock func() time.Time
}

func NewCorrectSetUseCase(
	workoutRepo WorkoutRepository,
	workoutViewRepo WorkoutViewRepository,
	publisher EventPublisher,
) *CorrectSetUseCase {
	return &CorrectSetUseCase{
		workoutRepo:     workoutRepo,
		workoutViewRepo: workoutViewRepo,
		publisher:       publisher,
		clock:           time.Now,
	}
}

func (uc *CorrectSetUseCase) Execute(
	ctx context.Context,
	cmd CorrectSetCommand,
) (*WorkoutView, error) {
	ctx, span := otel.Tracer("fitness/training").Start(
		ctx,
		"CorrectSet",
	)
	span.SetAttributes(
		attribute.String("workout.id", cmd.WorkoutID.String()),
		attribute.String("set.id", cmd.SetID.String()),
	)
	defer span.End()

	workout, err := uc.workoutRepo.Get(ctx, cmd.WorkoutID)
	if err != nil {
		return nil, err
	}

	if err := workout.CorrectSet(
		cmd.SetID,
		cmd.ExerciseID,
		cmd.Repetitions,
		cmd.Load,
		cmd.RIR,
		uc.clock(),
	); err != nil {
		return nil, err
	}

	events := workout.PendingEvents()

	if err := uc.workoutRepo.Save(ctx, workout); err != nil {
		return nil, err
	}
	if err := uc.publisher.Publish(ctx, events); err != nil {
		return nil, err
	}

	return uc.workoutViewRepo.Get(ctx, cmd.WorkoutID)
}
