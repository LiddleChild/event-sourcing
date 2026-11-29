package inventory

import (
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain"
)

type Inventory struct {
	ProductID string
	OnHand    uint
	Reserved  uint
	CreatedAt time.Time
	Version   uint

	events []domain.Event
}

func (i Inventory) Events() []domain.Event {
	return i.events
}

func (i Inventory) AvailableStock() uint {
	return i.OnHand - i.Reserved
}
