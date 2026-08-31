package application

import (
	"context"

	"github.com/Pengu1no/fitness/internal/training/domain"
)

type EventPublisher interface {
	Publish(ctx context.Context, events []domain.Event) error
}
