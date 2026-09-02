package config

import "errors"

var (
	ErrConfigFieldNotFound     = errors.New("config field not found")
	ErrConfigInvalidFieldValue = errors.New("invalid field value")
	ErrConfigValidationFailed  = errors.New("config validation failed")
)
