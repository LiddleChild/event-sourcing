package inventory

import (
	"errors"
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

func (i Inventory) Reserve(amount uint) (Inventory, error) {
	if i.OnHand-i.Reserved < amount {
		return Inventory{}, errors.New("not enough stock")
	}

	event := InventoryReservedEvent{
		ProductID:      i.ProductID,
		ReservedAmount: amount,
		ReservedAt:     time.Now(),
	}

	i = i.Apply(event)
	i.events = append(i.events, event)

	return i, nil
}

func (i Inventory) Receive(amount uint) Inventory {
	event := InventoryReceivedEvent{
		ProductID:      i.ProductID,
		ReceivedAmount: amount,
		ReceivedAt:     time.Now(),
	}

	i = i.Apply(event)
	i.events = append(i.events, event)

	return i
}

func (i Inventory) Release(amount uint) (Inventory, error) {
	if amount > i.Reserved {
		return Inventory{}, errors.New("cannot release more than reserved")
	}

	event := InventoryReleasedEvent{
		ProductID:      i.ProductID,
		ReleasedAmount: amount,
		ReleasedAt:     time.Now(),
	}

	i = i.Apply(event)
	i.events = append(i.events, event)

	return i, nil
}

func (i Inventory) Deduct(amount uint) (Inventory, error) {
	if amount > i.Reserved {
		return Inventory{}, errors.New("cannot deduct more than reserved")
	}

	event := InventoryDeductedEvent{
		ProductID:      i.ProductID,
		DeductedAmount: amount,
		DeductedAt:     time.Now(),
	}

	i = i.Apply(event)
	i.events = append(i.events, event)

	return i, nil
}

func (i Inventory) Apply(event domain.Event) Inventory {
	switch event := event.(type) {
	case InventoryCreatedEvent:
		i.ProductID = event.ProductID
		i.CreatedAt = event.CreatedAt

	case InventoryReservedEvent:
		i.Reserved += event.ReservedAmount

	case InventoryReceivedEvent:
		i.OnHand += event.ReceivedAmount

	case InventoryReleasedEvent:
		i.Reserved -= event.ReleasedAmount

	case InventoryDeductedEvent:
		i.OnHand -= event.DeductedAmount
		i.Reserved -= event.DeductedAmount
	}

	return i
}

func Rehydrate(events ...domain.Event) Inventory {
	inventory := New()

	for _, event := range events {
		inventory = inventory.Apply(event)
		inventory.Version++
	}

	return inventory
}
