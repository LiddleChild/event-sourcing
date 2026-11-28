package application

import (
	"context"

	"github.com/LiddleChild/event-soucing/internal/domain"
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

type OrderEventRepository interface {
	Append(ctx context.Context, id string, currentVersion uint, events []domain.Event) error
	ListByID(ctx context.Context, id string) ([]domain.Event, error)
	ListAll(ctx context.Context) ([]domain.Event, error)
}
