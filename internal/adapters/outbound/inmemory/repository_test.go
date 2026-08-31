package inmemory_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/adapters/outbound/inmemory"
	"github.com/Pengu1no/fitness/internal/training/application"
	"github.com/Pengu1no/fitness/internal/training/domain"
)

func TestWorkoutRepository_RebuildFromEvents(t *testing.T) {
	ctx := context.Background()

	repo := inmemory.NewWorkoutRepository()

	workoutID := uuid.NewV7()

	workout := domain.NewWorkout(
		workoutID,
		time.Now(),
	)

	if err := repo.Save(ctx, workout); err != nil {
		t.Fatalf("save workout: %v\n", err)
	}

	uc := application.NewCompleteSetUseCase(repo)

	exerciseID := uuid.NewV7()
	if err := uc.Execute(ctx, application.CompleteSetCommand{
		CommandID:   uuid.NewV7(),
		WorkoutID:   workoutID,
		ExerciseID:  exerciseID,
		Repetitions: 12,
		Load: domain.Weight{
			Value: 60,
			Unit:  1,
		},
	}); err != nil {
		t.Fatalf("complete first set\n")
	}

	if err := uc.Execute(ctx, application.CompleteSetCommand{
		CommandID:   uuid.NewV7(),
		WorkoutID:   workoutID,
		ExerciseID:  exerciseID,
		Repetitions: 10,
		Load: domain.Weight{
			Value: 60,
			Unit:  1,
		},
	}); err != nil {
		t.Fatalf("complete second set\n")
	}

	got, err := repo.Get(ctx, workoutID)
	if err != nil {
		t.Fatalf("get workout: %v\n", err)
	}

	if got.Status != domain.WorkoutActive {
		t.Fatalf("expected workout to be active, got %v\n", got.Status)
	}

	if len(got.Sets) != 2 {
		t.Fatalf("expected 2 sets, got %v\n", len(got.Sets))
	}
}
