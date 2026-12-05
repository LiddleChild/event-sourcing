package domain

import "time"

const (
	AggregateTypeOrder     = "order"
	AggregateTypeInventory = "inventory"
)

const (
	EventTypeOrderCreated   = "order.created"
	EventTypeOrderCancelled = "order.cancelled"
	EventTypeOrderCompleted = "order.completed"

	EventTypeInventoryCreated  = "inventory.created"
	EventTypeInventoryReserved = "inventory.reserved"
	EventTypeInventoryReceived = "inventory.received"
	EventTypeInventoryReleased = "inventory.released"
	EventTypeInventoryDeducted = "inventory.deducted"
)

type Event interface {
	AggregateType() string
	AggregateID() string
	Name() string
	OccurredAt() time.Time
}
