package order

import (
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain"
)

var _ domain.Event = OrderCreatedEvent{}

type OrderCreatedEvent struct {
	ID        string
	Items     []OrderItem
	CreatedAt time.Time
}

func (event OrderCreatedEvent) AggregateType() string {
	return domain.AggregateTypeOrder
}

func (event OrderCreatedEvent) AggregateID() string {
	return event.ID
}

func (event OrderCreatedEvent) Name() string {
	return domain.EventTypeOrderCreated
}

func (event OrderCreatedEvent) OccurredAt() time.Time {
	return event.CreatedAt
}

var _ domain.Event = OrderCancelledEvent{}

type OrderCancelledEvent struct {
	ID          string
	CancelledAt time.Time
}

func (event OrderCancelledEvent) AggregateType() string {
	return domain.AggregateTypeOrder
}

func (event OrderCancelledEvent) AggregateID() string {
	return event.ID
}

func (event OrderCancelledEvent) Name() string {
	return domain.EventTypeOrderCancelled
}

func (event OrderCancelledEvent) OccurredAt() time.Time {
	return event.CancelledAt
}

var _ domain.Event = OrderCompletedEvent{}

type OrderCompletedEvent struct {
	ID          string
	CompletedAt time.Time
}

func (event OrderCompletedEvent) AggregateType() string {
	return domain.AggregateTypeOrder
}

func (event OrderCompletedEvent) AggregateID() string {
	return event.ID
}

func (event OrderCompletedEvent) Name() string {
	return domain.EventTypeOrderCompleted
}

func (event OrderCompletedEvent) OccurredAt() time.Time {
	return event.CompletedAt
}
