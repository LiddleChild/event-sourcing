package handler

import (
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain/order"
)

type CreateOrderRequest struct {
	Items []CreateOrderItemRequest `json:"items" validate:"required,dive,required"`
}

type CreateOrderItemRequest struct {
	ProductID string `json:"product_id" validate:"required"`
	Quantity  uint   `json:"quantity" validate:"min=1"`
}

type Order struct {
	ID        string      `json:"id"`
	Status    string      `json:"status"`
	Items     []OrderItem `json:"items"`
	CreatedAt string      `json:"created_at"`
}

type OrderItem struct {
	ProductID    string `json:"product_id"`
	ProductSKU   string `json:"product_sku"`
	ProductName  string `json:"product_name"`
	ProductPrice string `json:"product_price"`
	Quantity     uint   `json:"quantity"`
}

type OrderList struct {
	Data []Order `json:"data"`
}

func toOrder(value order.Order) Order {
	items := make([]OrderItem, 0, len(value.Items))
	for _, item := range value.Items {
		items = append(items, OrderItem{
			ProductID:    item.ProductID,
			ProductSKU:   item.ProductSKU,
			ProductName:  item.ProductName,
			ProductPrice: item.ProductPrice.String(),
			Quantity:     item.Quantity,
		})
	}

	return Order{
		ID:        value.ID,
		Status:    string(value.Status),
		Items:     items,
		CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}
