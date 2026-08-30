package application

import (
	"context"
	"uuid"

	"github.com/Pengu1no/fitness/internal/training/domain"
)

type WorkoutRepository interface {
	Get(ctx context.Context, id uuid.UUID) (*domain.Workout, error)
	Save(ctx context.Context, workout *domain.Workout) error
}
