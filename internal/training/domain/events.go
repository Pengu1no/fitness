package domain

import (
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/util"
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

type SetCorrections struct {
	ExerciseID  util.Optional[uuid.UUID]
	Repetitions util.Optional[int]
	Load        util.Optional[float64]
	RIR         util.Optional[*int]
}

type SetCorrected struct {
	ID        uuid.UUID
	WorkoutID uuid.UUID
	SetID     uuid.UUID
	Changes   SetCorrections
	timestamp time.Time
}

func (e SetCorrected) EventID() uuid.UUID {
	return e.ID
}

func (e SetCorrected) OccurredAt() time.Time {
	return e.timestamp
}
