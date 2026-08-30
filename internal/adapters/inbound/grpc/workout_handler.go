package grpc

import (
	"context"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	proto "github.com/Pengu1no/fitness/api/proto/gen"
	"github.com/Pengu1no/fitness/internal/training/application"
	"github.com/Pengu1no/fitness/internal/training/domain"
)

type WorkoutHandler struct {
	proto.UnimplementedWorkoutServiceServer

	completeSet *application.CompleteSetUseCase
}

func NewWorkoutHandler(
	uc *application.CompleteSetUseCase,
) *WorkoutHandler {
	return &WorkoutHandler{
		completeSet: uc,
	}
}

func (h *WorkoutHandler) CompleteSet(
	ctx context.Context,
	req *proto.CompleteSetRequest,
) (*proto.CompleteSetResponse, error) {
	cmdID, err := uuid.Parse(req.CommandId)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid command_id",
		)
	}

	workoutID, err := uuid.Parse(req.WorkoutId)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid workout_id",
		)
	}

	exerciseID, err := uuid.Parse(req.ExerciseId)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid exercise_id",
		)
	}

	if req.Weight == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"weight is required",
		)
	}

	var rir *int
	if req.Rir != nil {
		v := int(*req.Rir)
		rir = &v
	}

	err = h.completeSet.Execute(
		ctx,
		application.CompleteSetCommand{
			CommandID:   cmdID,
			UserID:      userIDFromCtx(ctx),
			WorkoutID:   workoutID,
			ExerciseID:  exerciseID,
			Repetitions: int(req.Repetitions),
			Load: domain.Weight{
				Unit:  int(req.Weight.Unit),
				Value: req.Weight.Value,
			},
			RIR: rir,
		},
	)

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &proto.CompleteSetResponse{}, nil
}
