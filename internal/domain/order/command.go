package order

import (
	"time"

	"github.com/segmentio/ksuid"
	"github.com/shopspring/decimal"
)

type CreateCommand struct {
	OrderItems []OrderItemParam
}

type OrderItemParam struct {
	ProductID    string
	ProductSKU   string
	ProductName  string
	ProductPrice decimal.Decimal
	Quantity     uint
}

func Create(cmd CreateCommand) Order {
	now := time.Now()

	items := make([]OrderItem, len(cmd.OrderItems))
	for i, param := range cmd.OrderItems {
		items[i] = OrderItem{
			ProductID:    param.ProductID,
			ProductSKU:   param.ProductSKU,
			ProductName:  param.ProductName,
			ProductPrice: param.ProductPrice,
			Quantity:     param.Quantity,
		}
	}

	return Order{
		ID:          ksuid.New().String(),
		Status:      OrderStatusPending,
		Items:       items,
		CreatedAt:   now,
		CompletedAt: nil,
		CancelledAt: nil,
		Version:     0,
	}
}
