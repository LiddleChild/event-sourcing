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

func (OrderCreatedEvent) Name() string {
	return "order.created"
}

func (event OrderCreatedEvent) OccurredAt() time.Time {
	return event.CreatedAt
}

var _ domain.Event = OrderCancelledEvent{}

type OrderCancelledEvent struct {
	ID          string
	CancelledAt time.Time
}

func (OrderCancelledEvent) Name() string {
	return "order.cancelled"
}

func (event OrderCancelledEvent) OccurredAt() time.Time {
	return event.CancelledAt
}

var _ domain.Event = OrderCompletedEvent{}

type OrderCompletedEvent struct {
	ID          string
	CompletedAt time.Time
}

func (OrderCompletedEvent) Name() string {
	return "order.completed"
}

func (event OrderCompletedEvent) OccurredAt() time.Time {
	return event.CompletedAt
}
