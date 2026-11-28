package handler

import (
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain/product"
)

type ProductRequest struct {
	SKU         string `json:"sku" validate:"required"`
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"required"`

	// Price is in smallest unit (1 = 0.01)
	Price uint64 `json:"price" validate:"min=1"`
}

type Product struct {
	ID          string `json:"id"`
	SKU         string `json:"sku"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       string `json:"price"`
	CreatedAt   string `json:"created_at"`
}

func toProductResponse(value product.Product) Product {
	return Product{
		ID:          value.ID,
		SKU:         value.SKU,
		Name:        value.Name,
		Description: value.Description,
		Price:       value.Price.String(),
		CreatedAt:   value.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}
