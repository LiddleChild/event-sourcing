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
	return Product{
		ID:          ksuid.New().String(),
		SKU:         cmd.SKU,
		Name:        cmd.Name,
		Description: cmd.Description,
		Price:       cmd.Price,
		CreatedAt:   time.Now(),
	}
}

type UpdateCommand struct {
	SKU         string
	Name        string
	Description string
	Price       decimal.Decimal
}

func (p Product) Update(cmd UpdateCommand) Product {
	p.SKU = cmd.SKU
	p.Name = cmd.Name
	p.Description = cmd.Description
	p.Price = cmd.Price

	return p
}
