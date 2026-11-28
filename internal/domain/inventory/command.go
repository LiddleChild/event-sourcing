package inventory

import (
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain"
)

func New() Inventory {
	return Inventory{
		Version: 0,
	}
}

func Create(productID string) Inventory {
	event := InventoryCreatedEvent{
		ProductID: productID,
		CreatedAt: time.Now(),
	}

	inventory := New().Apply(event)
	inventory.events = append(inventory.events, event)

	return inventory
}

func (i Inventory) Apply(event domain.Event) Inventory {
	switch event := event.(type) {
	case InventoryCreatedEvent:
		i.ProductID = event.ProductID
		i.CreatedAt = event.CreatedAt
	}

	return i
}
