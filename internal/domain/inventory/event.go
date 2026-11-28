package inventory

import (
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain"
)

var _ domain.Event = InventoryCreatedEvent{}

type InventoryCreatedEvent struct {
	ProductID string
	CreatedAt time.Time
}

func (event InventoryCreatedEvent) AggregateType() string {
	return "inventory"
}

func (event InventoryCreatedEvent) AggregateID() string {
	return event.ProductID
}

func (event InventoryCreatedEvent) Name() string {
	return "inventory.created"
}

func (event InventoryCreatedEvent) OccurredAt() time.Time {
	return event.CreatedAt
}
