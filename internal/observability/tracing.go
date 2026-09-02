package observability

import (
	"context"

	"github.com/Pengu1no/fitness/internal/config"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

func InitTracing(
	ctx context.Context,
	settings config.ObservabilityConfig,
) (func(context.Context) error, error) {
	traceOptions := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint(settings.OTLP.Endpoint),
	}
	if settings.OTLP.Insecure {
		traceOptions = append(traceOptions, otlptracegrpc.WithInsecure())
	}

	exporter, err := otlptracegrpc.New(
		ctx,
		traceOptions...,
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

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(provider)

	return provider.Shutdown, nil
}
