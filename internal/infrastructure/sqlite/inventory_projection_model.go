package sqlite

import (
	"fmt"
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain/inventory"
)

type inventoryProjectionModel struct {
	ProductID string
	OnHand    uint
	Reserved  uint
	CreatedAt string
	Version   uint
}

func toInventoryProjectionModel(value inventory.Inventory) inventoryProjectionModel {
	return inventoryProjectionModel{
		ProductID: value.ProductID,
		OnHand:    value.OnHand,
		Reserved:  value.Reserved,
		CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano),
		Version:   value.Version,
	}
}

func (model inventoryProjectionModel) toDomain() (inventory.Inventory, error) {
	createdAt, err := time.Parse(time.RFC3339Nano, model.CreatedAt)
	if err != nil {
		return inventory.Inventory{}, fmt.Errorf("parse created_at: %w", err)
	}

	return inventory.Inventory{
		ProductID: model.ProductID,
		OnHand:    model.OnHand,
		Reserved:  model.Reserved,
		CreatedAt: createdAt,
		Version:   model.Version,
	}, nil
}
