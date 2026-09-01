package grpc

import (
	"context"
	"errors"
	"uuid"

	proto "github.com/Pengu1no/fitness/api/proto/gen"
	"github.com/Pengu1no/fitness/internal/training/application"
)

func userIDFromCtx(ctx context.Context) uuid.UUID {
	return uuid.Nil()
}

func toDomainWeight(weight *proto.Weight) (float64, error) {
	if weight == nil {
		return 0, nil
	}

	var multiplier float64
	switch weight.Unit {
	case proto.WeightUnit_WEIGHT_UNIT_KG:
		multiplier = 1
	case proto.WeightUnit_WEIGHT_UNIT_LB:
		multiplier = 0.4536

	default:
		return 0, errors.New("unsupported weight unit")
	}

	return weight.Value * multiplier, nil
}

func mapWorkoutView(view application.WorkoutView) *proto.WorkoutFullData {
	sets := make([]*proto.SetView, 0, len(view.Sets))
	for _, s := range view.Sets {
		var rir *int32
		if s.RIR != nil {
			v := int32(*s.RIR)
			rir = &v
		}
		sets = append(sets, &proto.SetView{
			SetId:       s.ID.String(),
			ExerciseId:  s.ExerciseID.String(),
			Repetitions: int32(s.Repetitions),
			Load: &proto.Weight{
				Value: s.LoadKilos,
				Unit:  proto.WeightUnit_WEIGHT_UNIT_KG,
			},
			Rir:         rir,
			CompletedAt: s.CompletedAt.UTC().UnixMilli(),
		})
	}

	var fVal *int64
	if view.FinishedAt != nil {
		v := view.FinishedAt.UTC().UnixMilli()
		fVal = &v
	}

	return &proto.WorkoutFullData{
		WorkoutId:  view.ID.String(),
		StartedAt:  view.StartedAt.UTC().UnixMilli(),
		FinishedAt: fVal,
		Sets:       sets,
	}
}
