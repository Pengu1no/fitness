package observability

import (
	"context"
	"log/slog"
	"os"

	"github.com/Pengu1no/fitness/internal/config"
	slogmulti "github.com/samber/slog-multi"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

func InitLogging(
	ctx context.Context,
	settings config.ObservabilityConfig,
) (func(context.Context) error, error) {
	logOptions := []otlploggrpc.Option{
		otlploggrpc.WithEndpoint(settings.OTLP.Endpoint),
	}
	if settings.OTLP.Insecure {
		logOptions = append(logOptions, otlploggrpc.WithInsecure())
	}

	exporter, err := otlploggrpc.New(
		ctx,
		logOptions...,
	)
	if err != nil {
		return nil, err
	}

	res, err := resource.New(
		ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String("fitness"),
		),
	)
	if err != nil {
		return nil, err
	}

	provider := log.NewLoggerProvider(
		log.WithProcessor(
			log.NewBatchProcessor(exporter),
		),
		log.WithResource(res),
	)

	otelHandler := otelslog.NewHandler(
		"fitness",
		otelslog.WithLoggerProvider(provider),
	)

	stdoutHandler := slog.NewTextHandler(
		os.Stdout,
		&slog.HandlerOptions{
			Level: slog.LevelInfo,
		},
	)

	handler := slogmulti.Fanout(
		stdoutHandler,
		otelHandler,
	)

	logger := slog.New(handler)
	slog.SetDefault(logger)

	return provider.Shutdown, nil
}
