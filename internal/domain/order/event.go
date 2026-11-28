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
