package domain

import (
	"time"
	"uuid"
)

func newEventID() uuid.UUID {
	return uuid.NewV7()
}

type Event interface {
	EventID() uuid.UUID
	OccurredAt() time.Time
}

type SetCompleted struct {
	ID        uuid.UUID
	WorkoutID uuid.UUID
	Set       Set

	timestamp time.Time
}

func (e SetCompleted) EventID() uuid.UUID {
	return e.ID
}

func (e SetCompleted) OccurredAt() time.Time {
	return e.timestamp
}

type WorkoutStarted struct {
	ID        uuid.UUID
	WorkoutID uuid.UUID
	timestamp time.Time
}

func (e WorkoutStarted) EventID() uuid.UUID {
	return e.ID
}

func (e WorkoutStarted) OccurredAt() time.Time {
	return e.timestamp
}

type WorkoutFinished struct {
	ID        uuid.UUID
	WorkoutID uuid.UUID
	timestamp time.Time
}

func (e WorkoutFinished) EventID() uuid.UUID {
	return e.ID
}

func (e WorkoutFinished) OccurredAt() time.Time {
	return e.timestamp
}
