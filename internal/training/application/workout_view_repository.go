package application

import (
	"context"
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/training/domain"
)

type WorkoutViewRepository interface {
	Create(ctx context.Context, view WorkoutView) error
	AddSet(ctx context.Context, workoutID uuid.UUID, set SetView) error
	Finish(ctx context.Context, workoutID uuid.UUID, finishedAt time.Time) error
	CorrectSet(ctx context.Context, workoutID uuid.UUID, setID uuid.UUID, changes domain.SetCorrections) error
	Get(ctx context.Context, id uuid.UUID) (*WorkoutView, error)
}
