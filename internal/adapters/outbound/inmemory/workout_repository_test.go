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
	viewRepo := inmemory.NewWorkoutViewRepository()
	projection := application.NewWorkoutProjection(viewRepo)
	publisher := inmemory.NewEventPublisher(projection)
	deduplication := inmemory.NewDeduplicationStore()

	workoutID := uuid.NewV7()

	workout := domain.NewWorkout(
		workoutID,
		time.Now(),
	)

	if err := repo.Save(ctx, workout); err != nil {
		t.Fatalf("save workout: %v\n", err)
	}

	uc := application.NewCompleteSetUseCase(repo, publisher, deduplication)

	exerciseID := uuid.NewV7()
	if err := uc.Execute(ctx, application.CompleteSetCommand{
		CommandID:   uuid.NewV7(),
		WorkoutID:   workoutID,
		ExerciseID:  exerciseID,
		Repetitions: 12,
		Load:        60,
	}); err != nil {
		t.Fatalf("complete first set\n")
	}

	if err := uc.Execute(ctx, application.CompleteSetCommand{
		CommandID:   uuid.NewV7(),
		WorkoutID:   workoutID,
		ExerciseID:  exerciseID,
		Repetitions: 10,
		Load:        60,
	}); err != nil {
		t.Fatalf("complete second set\n")
	}

	got, err := repo.Get(ctx, workoutID)
	if err != nil {
		t.Fatalf("get workout: %v\n", err)
	}

	if got.Status != domain.StatusWorkoutActive {
		t.Fatalf("expected workout to be active, got %v\n", got.Status)
	}

	if len(got.Sets) != 2 {
		t.Fatalf("expected 2 sets, got %v\n", len(got.Sets))
	}
}
