package order

import (
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain"
)

type Order struct {
	ID          string
	Status      OrderStatus
	Items       []OrderItem
	CreatedAt   time.Time
	CompletedAt *time.Time
	CancelledAt *time.Time
	Version     uint

	events []domain.Event
}

func (order Order) Events() []domain.Event {
	return order.events
}
