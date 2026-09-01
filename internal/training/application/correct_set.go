package application

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/util"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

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
	deduplication   DeduplicationStore

	clock func() time.Time
}

func NewCorrectSetUseCase(
	workoutRepo WorkoutRepository,
	workoutViewRepo WorkoutViewRepository,
	publisher EventPublisher,
	deduplication DeduplicationStore,
) *CorrectSetUseCase {
	return &CorrectSetUseCase{
		workoutRepo:     workoutRepo,
		workoutViewRepo: workoutViewRepo,
		publisher:       publisher,
		deduplication:   deduplication,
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

	if err := uc.deduplication.TryAcquire(ctx, cmd.CommandID); err != nil {
		return nil, err
	}

	workout, err := uc.workoutRepo.Get(ctx, cmd.WorkoutID)
	if err != nil {
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		err = errors.Join(err, e)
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
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		err = errors.Join(err, e)
		return nil, err
	}

	events := workout.PendingEvents()

	if err := uc.workoutRepo.Save(ctx, workout); err != nil {
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		err = errors.Join(err, e)
		return nil, err
	}
	if err := uc.publisher.Publish(ctx, events); err != nil {
		e := uc.deduplication.Fail(ctx, cmd.CommandID)
		err = errors.Join(err, e)
		return nil, err
	}

	if err := uc.deduplication.Complete(ctx, cmd.CommandID); err != nil {
		return nil, err
	}

	return uc.workoutViewRepo.Get(ctx, cmd.WorkoutID)
}
