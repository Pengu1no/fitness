package application

import (
	"context"
	"uuid"
)

type GetWorkoutQuery struct {
	WorkoutID uuid.UUID
}

type GetWorkoutUseCase struct {
	views WorkoutViewRepository
}

func NewGetWorkoutUseCase(views WorkoutViewRepository) *GetWorkoutUseCase {
	return &GetWorkoutUseCase{
		views: views,
	}
}

func (uc *GetWorkoutUseCase) Execute(
	ctx context.Context,
	query GetWorkoutQuery,
) (*WorkoutView, error) {
	return uc.views.Get(
		ctx,
		query.WorkoutID,
	)
}
