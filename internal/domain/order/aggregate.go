package order

import (
	"time"
)

type Order struct {
	ID          string
	Status      OrderStatus
	Items       []OrderItem
	CreatedAt   time.Time
	CompletedAt *time.Time
	CancelledAt *time.Time
	Version     uint
}
