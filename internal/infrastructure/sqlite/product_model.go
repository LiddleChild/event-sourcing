package sqlite

import (
	"fmt"
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain/product"
	"github.com/shopspring/decimal"
)

type productModel struct {
	ID          string
	SKU         string
	Name        string
	Description string
	Price       string
	CreatedAt   string
}

func toProductModel(product product.Product) productModel {
	return productModel{
		ID:          product.ID,
		SKU:         product.SKU,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price.String(),
		CreatedAt:   product.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (model productModel) toDomain() (product.Product, error) {
	price, err := decimal.NewFromString(model.Price)
	if err != nil {
		return product.Product{}, fmt.Errorf("parse price for product %q: %w", model.ID, err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, model.CreatedAt)
	if err != nil {
		return product.Product{}, fmt.Errorf("parse created_at for product %q: %w", model.ID, err)
	}

	return product.Product{
		ID:          model.ID,
		SKU:         model.SKU,
		Name:        model.Name,
		Description: model.Description,
		Price:       price,
		CreatedAt:   createdAt,
	}, nil
}
