package domain

import (
	"time"
	"uuid"
)

type WorkoutStatus int

const (
	WorkoutActive WorkoutStatus = iota
	WorkoutFinished
)

type Workout struct {
	ID         uuid.UUID
	Status     WorkoutStatus
	StartedAt  time.Time
	FinishedAt *time.Time

	Sets []Set

	pendingEvents []any
}

func NewWorkout(id uuid.UUID, startedAt time.Time) *Workout {
	return &Workout{
		ID:            id,
		Status:        WorkoutActive,
		StartedAt:     startedAt,
		Sets:          make([]Set, 0),
		pendingEvents: make([]any, 0),
	}
}

func (w *Workout) CompleteSet(
	setID uuid.UUID,
	exerciseID uuid.UUID,
	repetitions int,
	load Weight,
	rir *int,
	now time.Time,
) error {
	if w.Status != WorkoutActive {
		return ErrWorkoutFinished
	}

	if repetitions <= 0 {
		return ErrInvalidRepetitions
	}

	event := SetCompleted{
		EventID:   newEventID(),
		WorkoutID: w.ID,
		Set: Set{
			ID:          setID,
			ExerciseID:  exerciseID,
			Repetitions: repetitions,
			Load:        load,
			RIR:         rir,
			CompletedAt: now,
		},
		OccurredAt: now,
	}

	w.apply(event)
	w.pendingEvents = append(w.pendingEvents, event)

	return nil
}

func (w *Workout) apply(event any) {
	switch e := event.(type) {
	case SetCompleted:
		w.Sets = append(w.Sets, e.Set)
	}
}
