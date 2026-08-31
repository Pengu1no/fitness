package domain

import "errors"

var (
	ErrWorkoutFinished    = errors.New("workout is already finished")
	ErrInvalidRepetitions = errors.New("repetitions must be greater than zero")
	ErrInvalidSet         = errors.New("specified set id is not found")
	ErrInvalidRir         = errors.New("rir must be greater or equal than zero")
)
