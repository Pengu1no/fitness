package domain

import (
	"time"
	"uuid"
)

type Weight struct {
	Unit  int
	Value float64
}

type Set struct {
	ID          uuid.UUID
	ExerciseID  uuid.UUID
	Repetitions int
	Load        Weight
	RIR         *int
	CompletedAt time.Time
}
