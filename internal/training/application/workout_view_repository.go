package application

import (
	"context"
	"uuid"
)

type WorkoutViewRepository interface {
	Get(
		ctx context.Context,
		id uuid.UUID,
	) (*WorkoutView, error)

	Save(
		ctx context.Context,
		view *WorkoutView,
	) error
}
