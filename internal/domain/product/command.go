package product

import (
	"time"

	"github.com/segmentio/ksuid"
	"github.com/shopspring/decimal"
)

type CreateCommand struct {
	SKU         string
	Name        string
	Description string
	Price       decimal.Decimal
}

func Create(cmd CreateCommand) Product {
	now := time.Now()
	return Product{
		ID:          ksuid.New().String(),
		SKU:         cmd.SKU,
		Name:        cmd.Name,
		Description: cmd.Description,
		Price:       cmd.Price,
		CreatedAt:   now,
		Version:     0,
	}
}
