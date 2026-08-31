package domain

import (
	"time"
	"uuid"
)

type Set struct {
	ID          uuid.UUID
	ExerciseID  uuid.UUID
	Repetitions int
	LoadKilos   float64
	RIR         *int
	CompletedAt time.Time
}
