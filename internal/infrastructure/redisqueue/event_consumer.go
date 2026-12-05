package redisqueue

import (
	"context"
	"log/slog"

	"github.com/LiddleChild/event-soucing/internal/application/inventory"
	"github.com/LiddleChild/event-soucing/internal/application/order"
	"github.com/LiddleChild/event-soucing/internal/domain"
	"github.com/hibiken/asynq"
)

type EventConsumerFunc func(ctx context.Context, event domain.Event) error

type EventConsumer struct {
	inventorySvc inventory.Service
	orderSvc     order.Service
}

func NewEventConsumer(
	inventorySvc inventory.Service,
	orderSvc order.Service,
) *EventConsumer {
	return &EventConsumer{
		inventorySvc: inventorySvc,
		orderSvc:     orderSvc,
	}
}

func (c *EventConsumer) Handle(ctx context.Context, t *asynq.Task) error {
	if err := c.handle(ctx, t); err != nil {
		slog.Error(
			"error occured while consuming task",
			"error", err.Error(),
		)

		return err
	}

	return nil
}

func (c *EventConsumer) handle(ctx context.Context, t *asynq.Task) error {
	event, err := toDomainEvent(t)
	if err != nil {
		return err
	}

	switch event.AggregateType() {
	case domain.AggregateTypeInventory:
		return c.inventorySvc.ConsumeEvent(ctx, event)

	case domain.AggregateTypeOrder:
		return c.orderSvc.ConsumeEvent(ctx, event)

	default:
		return nil
	}
}
