package main

import (
	"context"
	"log"
	"log/slog"
	"net"
	"os"
	"time"
	"uuid"

	proto "github.com/Pengu1no/fitness/api/proto/gen"
	grpcAdapter "github.com/Pengu1no/fitness/internal/adapters/inbound/grpc"
	"github.com/Pengu1no/fitness/internal/adapters/outbound/inmemory"
	"github.com/Pengu1no/fitness/internal/observability"
	"github.com/Pengu1no/fitness/internal/training/application"
	"github.com/Pengu1no/fitness/internal/training/domain"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx := context.Background()

	shutdownLogging, err := observability.InitLogging(ctx)
	if err != nil {
		slog.Error("failed to initialize logging", "error", err)
		os.Exit(1)
	}

	defer func() {
		if err := shutdownLogging(ctx); err != nil {
			os.Stderr.WriteString("failed to shutdown logging: " + err.Error() + "\n")
		}
	}()

	shutdownTracing, err := observability.InitTracing(ctx)
	if err != nil {
		slog.Error("failed to initialize tracing", "error", err)
		os.Exit(1)
	}

	defer func() {
		if err := shutdownTracing(ctx); err != nil {
			slog.Error("failed to shutdown tracing", "error", err)
		}
	}()

	repo := inmemory.NewWorkoutRepository()

	viewRepo := inmemory.NewWorkoutViewRepository()
	projection := application.NewWorkoutProjection(viewRepo)
	publisher := inmemory.NewEventPublisher(projection)

	completeSet := application.NewCompleteSetUseCase(repo, publisher)
	getWorkout := application.NewGetWorkoutUseCase(viewRepo)

	workoutID := uuid.NewV7()

	workout := domain.NewWorkout(workoutID, time.Now())
	events := workout.PendingEvents()

	if err := repo.Save(context.Background(), workout); err != nil {
		log.Fatal(err)
	}
	if err := publisher.Publish(context.Background(), events); err != nil {
		log.Fatal(err)
	}

	slog.Info("test workout created", "workout_id", workoutID.String())

	handler := grpcAdapter.NewWorkoutHandler(
		completeSet,
		getWorkout,
	)
	server := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

	proto.RegisterWorkoutServiceServer(server, handler)
	reflection.Register(server)

	listener, err := net.Listen("tcp", ":9090")
	if err != nil {
		slog.Error("failed to start tcp listener", "error", err)
		os.Exit(1)
	}

	slog.Info("gRPC server listening", "port", ":9090")

	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
