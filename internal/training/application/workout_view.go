package application

import (
	"time"
	"uuid"
)

type WorkoutView struct {
	ID         uuid.UUID
	StartedAt  time.Time
	FinishedAt *time.Time

	Sets []SetView
}

type SetView struct {
	ID          uuid.UUID
	ExerciseID  uuid.UUID
	Repetitions int
	LoadKilos   float64
	RIR         *int
	CompletedAt time.Time
}
