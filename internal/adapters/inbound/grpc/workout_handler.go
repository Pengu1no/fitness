package grpc

import (
	"context"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	proto "github.com/Pengu1no/fitness/api/proto/gen"
	"github.com/Pengu1no/fitness/internal/training/application"
	"github.com/Pengu1no/fitness/internal/util"
)

type WorkoutHandler struct {
	proto.UnimplementedWorkoutServiceServer

	completeSet   *application.CompleteSetUseCase
	getWorkout    *application.GetWorkoutUseCase
	startWorkout  *application.StartWorkoutUseCase
	finishWorkout *application.FinishWorkoutUseCase
	correctSet    *application.CorrectSetUseCase
}

func NewWorkoutHandler(
	completeSet *application.CompleteSetUseCase,
	getWorkout *application.GetWorkoutUseCase,
	startWorkout *application.StartWorkoutUseCase,
	finishWorkout *application.FinishWorkoutUseCase,
	correctSet *application.CorrectSetUseCase,
) *WorkoutHandler {
	return &WorkoutHandler{
		completeSet:   completeSet,
		getWorkout:    getWorkout,
		startWorkout:  startWorkout,
		finishWorkout: finishWorkout,
		correctSet:    correctSet,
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

	load, err := toDomainWeight(req.Weight)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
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
			Load:        load,
			RIR:         rir,
		},
	)

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &proto.CompleteSetResponse{}, nil
}

func (h *WorkoutHandler) GetWorkout(
	ctx context.Context,
	req *proto.GetWorkoutRequest,
) (*proto.WorkoutFullData, error) {
	workoutID, err := uuid.Parse(req.WorkoutId)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid workout_id",
		)
	}

	view, err := h.getWorkout.Execute(
		ctx,
		application.GetWorkoutQuery{
			WorkoutID: workoutID,
		},
	)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	response := mapWorkoutView(*view)

	return response, nil
}

func (h *WorkoutHandler) StartWorkout(
	ctx context.Context,
	req *proto.StartWorkoutRequest,
) (*proto.WorkoutFullData, error) {
	workout, err := h.startWorkout.Execute(
		ctx,
		application.StartWorkoutCommand{},
	)

	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return mapWorkoutView(*workout), nil
}

func (h *WorkoutHandler) FinishWorkout(
	ctx context.Context,
	req *proto.FinishWorkoutRequest,
) (*proto.WorkoutFullData, error) {
	workoutID, err := uuid.Parse(req.WorkoutId)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid workout_id",
		)
	}

	workout, err := h.finishWorkout.Execute(
		ctx,
		application.FinishWorkoutCommand{
			WorkoutID: workoutID,
		},
	)

	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return mapWorkoutView(*workout), nil
}

func (h *WorkoutHandler) CorrectSet(
	ctx context.Context,
	req *proto.CorrectSetRequest,
) (*proto.WorkoutFullData, error) {
	workoutID, err := uuid.Parse(req.WorkoutId)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid workout_id",
		)
	}
	commandID, err := uuid.Parse(req.CommandId)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid command_id",
		)
	}
	setID, err := uuid.Parse(req.SetId)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid set_id",
		)
	}
	var exerciseID util.Optional[uuid.UUID]
	if req.ExerciseId != nil {
		v, err := uuid.Parse(*req.ExerciseId)
		if err != nil {
			return nil, status.Error(
				codes.InvalidArgument,
				"invalid exercise_id",
			)
		}
		exerciseID = util.Optional[uuid.UUID]{
			IsPresent: true,
			Value:     v,
		}
	}
	var repetitions util.Optional[int]
	if req.Repetitions != nil {
		repetitions = util.Optional[int]{
			IsPresent: true,
			Value:     int(*req.Repetitions),
		}
	}
	var load util.Optional[float64]
	if req.Load != nil {
		v, err := toDomainWeight(req.Load)
		if err != nil {
			return nil, status.Error(
				codes.InvalidArgument,
				err.Error(),
			)
		}
		load = util.Optional[float64]{
			IsPresent: true,
			Value:     v,
		}
	}
	var rir util.Optional[*int]
	if req.Rir != nil {
		var rirVal *int
		if (*req.Rir).Value != nil {
			v := int(*(*req.Rir).Value)
			rirVal = &v
		}
		rir = util.Optional[*int]{
			IsPresent: true,
			Value:     rirVal,
		}
	}

	workout, err := h.correctSet.Execute(
		ctx,
		application.CorrectSetCommand{
			CommandID: commandID,
			WorkoutID: workoutID,
			SetID:     setID,

			ExerciseID:  exerciseID,
			Repetitions: repetitions,
			Load:        load,
			RIR:         rir,
		},
	)

	if err != nil {
		return nil, status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return mapWorkoutView(*workout), nil
}
