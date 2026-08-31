package grpc

import (
	"context"
	"errors"
	"uuid"

	proto "github.com/Pengu1no/fitness/api/proto/gen"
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
