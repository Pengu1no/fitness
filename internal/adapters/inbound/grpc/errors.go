package grpc

import (
	"errors"

	"github.com/Pengu1no/fitness/internal/training/application"
	"github.com/Pengu1no/fitness/internal/training/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toStatusError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidRepetitions), errors.Is(err, domain.ErrInvalidRir):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrInvalidSet):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrWorkoutFinished):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, application.ErrDeduplicationCommandNotFound), errors.Is(err, application.ErrDeduplicationCommandNotProcessing):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, application.ErrDeduplicationCommandAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())

	default:
		return status.Error(codes.Internal, err.Error())
	}
}
