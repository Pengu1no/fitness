package inmemory

import (
	"context"

	"github.com/Pengu1no/fitness/internal/training/application"
	"github.com/Pengu1no/fitness/internal/training/domain"
)

type EventPublisher struct {
	projection *application.WorkoutProjection
}

func NewEventPublisher(projection *application.WorkoutProjection) *EventPublisher {
	return &EventPublisher{
		projection: projection,
	}
}

func (p *EventPublisher) Publish(
	ctx context.Context,
	events []domain.Event,
) error {
	for _, event := range events {
		if err := p.projection.Handle(ctx, event); err != nil {
			return err
		}
	}

	return nil
}
