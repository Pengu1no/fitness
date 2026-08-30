package domain

import "errors"

var (
	ErrWorkoutFinished    = errors.New("workout is already finished")
	ErrInvalidRepetitions = errors.New("repetitions must be greater than zero")
)
