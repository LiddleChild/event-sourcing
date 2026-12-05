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

func (order Order) Cancel() (Order, error) {
	if order.Status != OrderStatusPending {
		return Order{}, errors.New("order is already at terminal status")
	}

	cancelledEvent := OrderCancelledEvent{
		ID:          order.ID,
		CancelledAt: time.Now(),
	}

	order = order.Apply(cancelledEvent)
	order.events = append(order.events, cancelledEvent)

	return order, nil
}

func (order Order) Complete() (Order, error) {
	if order.Status != OrderStatusPending {
		return Order{}, errors.New("order is already at terminal status")
	}

	completedEvent := OrderCompletedEvent{
		ID:          order.ID,
		CompletedAt: time.Now(),
	}

	order = order.Apply(completedEvent)
	order.events = append(order.events, completedEvent)

	return order, nil
}

func (order Order) Apply(event domain.Event) Order {
	switch event := event.(type) {
	case OrderCreatedEvent:
		order.ID = event.ID
		order.Status = OrderStatusPending
		order.Items = event.Items
		order.CreatedAt = event.CreatedAt

	case OrderCancelledEvent:
		order.Status = OrderStatusCancelled
		order.CancelledAt = &event.CancelledAt

	case OrderCompletedEvent:
		order.Status = OrderStatusCompleted
		order.CompletedAt = &event.CompletedAt
	}

	return order
}

func (order Order) Rehydrate(events ...domain.Event) Order {
	for _, event := range events {
		order = order.Apply(event)
		order.Version++
	}
	return order
}
