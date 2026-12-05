package application

import (
	"context"

	"github.com/LiddleChild/event-soucing/internal/domain"
	"github.com/LiddleChild/event-soucing/internal/domain/inventory"
	"github.com/LiddleChild/event-soucing/internal/domain/order"
	"github.com/LiddleChild/event-soucing/internal/domain/product"
)

type ProductRepository interface {
	Create(ctx context.Context, product product.Product) error
	List(ctx context.Context) ([]product.Product, error)
	GetBySKU(ctx context.Context, sku string) (product.Product, error)
	GetByID(ctx context.Context, id string) (product.Product, error)
	UpdateByID(ctx context.Context, product product.Product) error
	DeleteByID(ctx context.Context, id string) error
}

type EventRepository interface {
	Append(ctx context.Context, currentVersion uint, events []domain.Event) error
	ListByID(ctx context.Context, aggregateType, aggregateID string) ([]domain.Event, error)
	ListAll(ctx context.Context, aggregateType string) ([]domain.Event, error)
}

type EventPublisher interface {
	Publish(ctx context.Context, event domain.Event) error
}

type Atomic interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type InventoryProjectionRepository interface {
	GetByID(ctx context.Context, id string) (inventory.Inventory, error)
	List(ctx context.Context) ([]inventory.Inventory, error)
	Save(ctx context.Context, inventory inventory.Inventory) error
}

type OrderProjectionRepository interface {
	GetByID(ctx context.Context, id string) (order.Order, error)
	List(ctx context.Context) ([]order.Order, error)
	Save(ctx context.Context, order order.Order) error
}
