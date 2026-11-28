package order

import (
	"errors"
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain"
	"github.com/segmentio/ksuid"
)

func New() Order {
	return Order{
		Version: 0,
	}
}

type CreateCommand struct {
	Items []OrderItem
}

func Create(cmd CreateCommand) (Order, error) {
	if len(cmd.Items) == 0 {
		return Order{}, errors.New("empty items")
	}

	items := make([]OrderItem, len(cmd.Items))
	for i, param := range cmd.Items {
		items[i] = OrderItem{
			ProductID:    param.ProductID,
			ProductSKU:   param.ProductSKU,
			ProductName:  param.ProductName,
			ProductPrice: param.ProductPrice,
			Quantity:     param.Quantity,
		}
	}

	createdEvent := OrderCreatedEvent{
		ID:        ksuid.New().String(),
		Items:     items,
		CreatedAt: time.Now(),
	}

	order := New().Apply(createdEvent)
	order.events = append(order.events, createdEvent)

	return order, nil
}

func (order Order) Apply(event domain.Event) Order {
	switch event := event.(type) {
	case OrderCreatedEvent:
		order.ID = event.ID
		order.Status = OrderStatusPending
		order.Items = event.Items
		order.CreatedAt = event.CreatedAt
	}

	return order
}
