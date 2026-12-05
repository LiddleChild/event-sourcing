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
	return domain.AggregateTypeInventory
}

func (event InventoryCreatedEvent) AggregateID() string {
	return event.ProductID
}

func (event InventoryCreatedEvent) Name() string {
	return domain.EventTypeInventoryCreated
}

func (event InventoryCreatedEvent) OccurredAt() time.Time {
	return event.CreatedAt
}

var _ domain.Event = InventoryReservedEvent{}

type InventoryReservedEvent struct {
	ProductID      string
	ReservedAmount uint
	ReservedAt     time.Time
}

func (event InventoryReservedEvent) AggregateType() string {
	return domain.AggregateTypeInventory
}

func (event InventoryReservedEvent) AggregateID() string {
	return event.ProductID
}

func (event InventoryReservedEvent) Name() string {
	return domain.EventTypeInventoryReserved
}

func (event InventoryReservedEvent) OccurredAt() time.Time {
	return event.ReservedAt
}

type InventoryReceivedEvent struct {
	ProductID      string
	ReceivedAmount uint
	ReceivedAt     time.Time
}

func (event InventoryReceivedEvent) AggregateType() string {
	return domain.AggregateTypeInventory
}

func (event InventoryReceivedEvent) AggregateID() string {
	return event.ProductID
}

func (event InventoryReceivedEvent) Name() string {
	return domain.EventTypeInventoryReceived
}

func (event InventoryReceivedEvent) OccurredAt() time.Time {
	return event.ReceivedAt
}

type InventoryReleasedEvent struct {
	ProductID      string
	ReleasedAmount uint
	ReleasedAt     time.Time
}

func (event InventoryReleasedEvent) AggregateType() string {
	return domain.AggregateTypeInventory
}

func (event InventoryReleasedEvent) AggregateID() string {
	return event.ProductID
}

func (event InventoryReleasedEvent) Name() string {
	return domain.EventTypeInventoryReleased
}

func (event InventoryReleasedEvent) OccurredAt() time.Time {
	return event.ReleasedAt
}

type InventoryDeductedEvent struct {
	ProductID      string
	DeductedAmount uint
	DeductedAt     time.Time
}

func (event InventoryDeductedEvent) AggregateType() string {
	return domain.AggregateTypeInventory
}

func (event InventoryDeductedEvent) AggregateID() string {
	return event.ProductID
}

func (event InventoryDeductedEvent) Name() string {
	return domain.EventTypeInventoryDeducted
}

func (event InventoryDeductedEvent) OccurredAt() time.Time {
	return event.DeductedAt
}
