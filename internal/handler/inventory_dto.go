package handler

import (
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain/inventory"
)

type ReceiveInventoryRequest struct {
	Amount uint `json:"amount" validate:"min=1"`
}

type Inventory struct {
	ProductID string `json:"product_id"`
	OnHand    uint   `json:"on_hand"`
	Reserved  uint   `json:"reserved"`
	CreatedAt string `json:"created_at"`
}

type InventoryList struct {
	Data []Inventory `json:"data"`
}

func toInventory(value inventory.Inventory) Inventory {
	return Inventory{
		ProductID: value.ProductID,
		OnHand:    value.OnHand,
		Reserved:  value.Reserved,
		CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}
