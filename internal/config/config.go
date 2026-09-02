package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type StorageDriver string

const (
	StorageDriverInMemory StorageDriver = "inmemory"
	StorageDriverPostgres StorageDriver = "postgres"
)

var supportedDrivers = map[StorageDriver]struct{}{
	StorageDriverInMemory: struct{}{},
	// StorageDriverPostgres: struct{}{},
}

type GRPCConfig struct {
	Enabled bool
	Address string
}

func (c GRPCConfig) Validate() error {
	if c.Enabled && len(c.Address) == 0 {
		return fmt.Errorf("%w: GRPC_ADDRESS", ErrConfigInvalidFieldValue)
	}

	return nil
}

type TransportConfig struct {
	GRPC GRPCConfig
}

type StorageConfig struct {
	Driver StorageDriver
	DSN    string
}

type OTLPConfig struct {
	Endpoint string
	Insecure bool
}

type ObservabilityConfig struct {
	OTLP OTLPConfig
}

func (c ObservabilityConfig) Enabled() bool {
	return len(c.OTLP.Endpoint) > 0
}

type Config struct {
	Transport     TransportConfig
	Storage       StorageConfig
	Observability ObservabilityConfig
}

func Load() (Config, error) {
	// Try loading .env file
	// No problem if not exists, env might be already set as-is
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	// Transport

	transport := TransportConfig{
		GRPC: GRPCConfig{
			Enabled: optionalBool("GRPC_ENABLED", false),
			Address: optionalString("GRPC_ADDRESS", ":9090"),
		},
	}

	// Storage

	driver, err := requiredString("STORAGE_DRIVER")
	if err != nil {
		return Config{}, fmt.Errorf("%w: STORAGE_DRIVER", err)
	}
	if _, ok := supportedDrivers[StorageDriver(driver)]; !ok {
		return Config{}, fmt.Errorf("%w: STORAGE_DRIVER", ErrConfigInvalidFieldValue)
	}
	storage := StorageConfig{
		Driver: StorageDriver(driver),
		DSN:    optionalString("STORAGE_DSN", ""),
	}

	// Observability

	observability := ObservabilityConfig{
		OTLP: OTLPConfig{
			Endpoint: optionalString("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
			Insecure: optionalBool("OTEL_EXPORTER_OTLP_INSECURE", true),
		},
	}

	// Validate

	// At least one transport layer must be enabled
	if !transport.GRPC.Enabled {
		return Config{}, fmt.Errorf("%w: at least one transport layer must be enabled", ErrConfigValidationFailed)
	}
	if err := transport.GRPC.Validate(); err != nil {
		return Config{}, err
	}

	return Config{
		Transport:     transport,
		Storage:       storage,
		Observability: observability,
	}, nil
}
