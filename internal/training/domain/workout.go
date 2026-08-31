package domain

import (
	"time"
	"uuid"

	"github.com/Pengu1no/fitness/internal/util"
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
	if rir != nil && *rir < 0 {
		return ErrInvalidRir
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

func (w *Workout) CorrectSet(
	setID uuid.UUID,
	exerciseID util.Optional[uuid.UUID],
	repetitions util.Optional[int],
	load util.Optional[float64],
	rir util.Optional[*int],
	now time.Time,
) error {
	var found bool
	for _, set := range w.Sets {
		if set.ID == setID {
			found = true
			break
		}
	}
	if !found {
		return ErrInvalidSet
	}
	if repetitions.IsPresent && repetitions.Value <= 0 {
		return ErrInvalidRepetitions
	}
	if rir.IsPresent && rir.Value != nil && *rir.Value < 0 {
		return ErrInvalidRir
	}

	event := SetCorrected{
		ID:        newEventID(),
		WorkoutID: w.ID,
		SetID:     setID,
		Changes: SetCorrections{
			ExerciseID:  exerciseID,
			Repetitions: repetitions,
			Load:        load,
			RIR:         rir,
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

	case SetCorrected:
		for i := range w.Sets {
			if w.Sets[i].ID != e.SetID {
				continue
			}

			w.Sets[i].ExerciseID = e.Changes.ExerciseID.GetOrFallback(w.Sets[i].ExerciseID)
			w.Sets[i].Repetitions = e.Changes.Repetitions.GetOrFallback(w.Sets[i].Repetitions)
			w.Sets[i].LoadKilos = e.Changes.Load.GetOrFallback(w.Sets[i].LoadKilos)
			w.Sets[i].RIR = e.Changes.RIR.GetOrFallback(w.Sets[i].RIR)

			return
		}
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
