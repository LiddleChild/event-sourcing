package order

import "github.com/shopspring/decimal"

type OrderItem struct {
	ProductID    string
	ProductSKU   string
	ProductName  string
	ProductPrice decimal.Decimal
	Quantity     uint
}

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "PENDING"
	OrderStatusCompleted OrderStatus = "COMPLETED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
)
