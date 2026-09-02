package main

import (
	"context"
	"log"
	"log/slog"
	"net"
	"os"

	proto "github.com/Pengu1no/fitness/api/proto/gen"
	grpcAdapter "github.com/Pengu1no/fitness/internal/adapters/inbound/grpc"
	"github.com/Pengu1no/fitness/internal/adapters/outbound/inmemory"
	"github.com/Pengu1no/fitness/internal/config"
	"github.com/Pengu1no/fitness/internal/observability"
	"github.com/Pengu1no/fitness/internal/training/application"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	settings, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	if settings.Observability.Enabled() {
		shutdownLogging, err := observability.InitLogging(ctx, settings.Observability)
		if err != nil {
			slog.Error("failed to initialize logging", "error", err)
			os.Exit(1)
		}

		defer func() {
			if err := shutdownLogging(ctx); err != nil {
				os.Stderr.WriteString("failed to shutdown logging: " + err.Error() + "\n")
			}
		}()

		shutdownTracing, err := observability.InitTracing(ctx, settings.Observability)
		if err != nil {
			slog.Error("failed to initialize tracing", "error", err)
			os.Exit(1)
		}

		defer func() {
			if err := shutdownTracing(ctx); err != nil {
				slog.Error("failed to shutdown tracing", "error", err)
			}
		}()
	} else {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	}

	var workoutRepo application.WorkoutRepository
	var workoutViewRepo application.WorkoutViewRepository
	var workoutProjection *application.WorkoutProjection
	var eventPublisher application.EventPublisher
	var deduplicationStore application.DeduplicationStore

	switch settings.Storage.Driver {
	case config.StorageDriverInMemory:
		workoutRepo = inmemory.NewWorkoutRepository()
		workoutViewRepo = inmemory.NewWorkoutViewRepository()
		workoutProjection = application.NewWorkoutProjection(workoutViewRepo)
		eventPublisher = inmemory.NewEventPublisher(workoutProjection)
		deduplicationStore = inmemory.NewDeduplicationStore()
	default:
		// cannot get here anyway
	}

	completeSet := application.NewCompleteSetUseCase(workoutRepo, eventPublisher, deduplicationStore)
	getWorkout := application.NewGetWorkoutUseCase(workoutViewRepo)
	startWorkout := application.NewStartWorkoutUseCase(workoutRepo, workoutViewRepo, eventPublisher, deduplicationStore)
	finishWorkout := application.NewFinishWorkoutUseCase(workoutRepo, workoutViewRepo, eventPublisher)
	correctSet := application.NewCorrectSetUseCase(workoutRepo, workoutViewRepo, eventPublisher, deduplicationStore)

	handler := grpcAdapter.NewWorkoutHandler(
		completeSet,
		getWorkout,
		startWorkout,
		finishWorkout,
		correctSet,
	)
	var server *grpc.Server
	if settings.Observability.Enabled() {
		server = grpc.NewServer(
			grpc.StatsHandler(otelgrpc.NewServerHandler()),
		)
	} else {
		server = grpc.NewServer()
	}

	proto.RegisterWorkoutServiceServer(server, handler)
	reflection.Register(server)

	listener, err := net.Listen("tcp", settings.Transport.GRPC.Address)
	if err != nil {
		slog.Error("failed to start tcp listener", "error", err)
		os.Exit(1)
	}

	slog.Info("gRPC server listening", "port", settings.Transport.GRPC.Address)

	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
