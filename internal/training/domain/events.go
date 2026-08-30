package domain

import (
	"time"
	"uuid"
)

type SetCompleted struct {
	EventID   uuid.UUID
	WorkoutID uuid.UUID
	Set       Set

	OccurredAt time.Time
}

func newEventID() uuid.UUID {
	return uuid.NewV7()
}
