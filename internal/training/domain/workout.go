package domain

import (
	"time"
	"uuid"
)

type WorkoutStatus int

const (
	StatusWorkoutActive WorkoutStatus = iota
	StatusWorkoutFinished
)

type Workout struct {
	ID         uuid.UUID
	Status     WorkoutStatus
	StartedAt  time.Time
	FinishedAt *time.Time

	Sets []Set

	pendingEvents []Event
}

func NewWorkout(id uuid.UUID, startedAt time.Time) *Workout {
	w := NewEmptyWorkout(id)
	evt := WorkoutStarted{
		ID:        newEventID(),
		WorkoutID: id,
		timestamp: startedAt,
	}
	w.Apply(evt)
	w.pendingEvents = append(w.pendingEvents, evt)

	return w
}

func (w *Workout) CompleteSet(
	setID uuid.UUID,
	exerciseID uuid.UUID,
	repetitions int,
	load float64,
	rir *int,
	now time.Time,
) error {
	if w.Status != StatusWorkoutActive {
		return ErrWorkoutFinished
	}

	if repetitions <= 0 {
		return ErrInvalidRepetitions
	}

	event := SetCompleted{
		ID:        newEventID(),
		WorkoutID: w.ID,
		Set: Set{
			ID:          setID,
			ExerciseID:  exerciseID,
			Repetitions: repetitions,
			LoadKilos:   load,
			RIR:         rir,
			CompletedAt: now,
		},
		timestamp: now,
	}

	w.Apply(event)
	w.pendingEvents = append(w.pendingEvents, event)

	return nil
}

func (w *Workout) Finish(
	now time.Time,
) error {
	if w.Status != StatusWorkoutActive {
		return ErrWorkoutFinished
	}

	event := WorkoutFinished{
		ID:        newEventID(),
		WorkoutID: w.ID,
		timestamp: now,
	}

	w.Apply(event)
	w.pendingEvents = append(w.pendingEvents, event)

	return nil
}

func (w *Workout) Apply(event Event) {
	switch e := event.(type) {
	case WorkoutStarted:
		w.StartedAt = e.timestamp
		w.Status = StatusWorkoutActive

	case SetCompleted:
		w.Sets = append(w.Sets, e.Set)

	case WorkoutFinished:
		w.FinishedAt = &e.timestamp
		w.Status = StatusWorkoutFinished
	}
}

func (w *Workout) PendingEvents() []Event {
	return w.pendingEvents
}

func NewEmptyWorkout(id uuid.UUID) *Workout {
	return &Workout{
		ID:            id,
		Sets:          make([]Set, 0),
		pendingEvents: make([]Event, 0),
	}
}

func (w *Workout) ClearPendingEvents() {
	w.pendingEvents = w.pendingEvents[:0]
}
