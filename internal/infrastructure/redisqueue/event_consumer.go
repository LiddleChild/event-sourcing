package redisqueue

import (
	"context"

	"github.com/LiddleChild/event-soucing/internal/application/inventory"
	"github.com/LiddleChild/event-soucing/internal/domain"
	"github.com/hibiken/asynq"
)

type EventConsumerFunc func(ctx context.Context, event domain.Event) error

type EventConsumer struct {
	inventorySvc inventory.Service
}

func NewEventConsumer(
	inventorySvc inventory.Service,
) *EventConsumer {
	return &EventConsumer{
		inventorySvc: inventorySvc,
	}
}

func (c *EventConsumer) Handle(ctx context.Context, t *asynq.Task) error {
	event, err := toDomainEvent(t)
	if err != nil {
		return err
	}

	switch event.AggregateType() {
	case domain.AggregateTypeInventory:
		return c.inventorySvc.ConsumeEvent(ctx, event)

	default:
		return nil
	}
}
