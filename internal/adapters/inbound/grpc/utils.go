package grpc

import (
	"context"
	"uuid"
)

func userIDFromCtx(ctx context.Context) uuid.UUID {
	return uuid.Nil()
}
