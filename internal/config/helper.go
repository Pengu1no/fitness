package config

import (
	"fmt"
	"os"
	"strconv"
)

func requiredString(key string) (string, error) {
	if value, ok := os.LookupEnv(key); ok {
		return value, nil
	}
	return "", fmt.Errorf("%w: %s", ErrConfigFieldNotFound, key)
}

func optionalString(key string, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

func optionalBool(key string, defaultValue bool) bool {
	if strVal, ok := os.LookupEnv(key); ok {
		val, err := strconv.ParseBool(strVal)
		if err != nil {
			// might be better to throw ErrConfigInvalidFieldValue
			// not sure for now
			return defaultValue
		}
		return val
	}
	return defaultValue
}
