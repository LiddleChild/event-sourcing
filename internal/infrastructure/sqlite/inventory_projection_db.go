package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain/inventory"
)

var _ application.InventoryProjectionRepository = (*InventoryProjectionDatabase)(nil)

type InventoryProjectionDatabase struct {
	client *Client
}

func NewInventoryProjectionDatabase(client *Client) *InventoryProjectionDatabase {
	return &InventoryProjectionDatabase{
		client: client,
	}
}

func (db InventoryProjectionDatabase) GetByID(ctx context.Context, id string) (inventory.Inventory, error) {
	const query = `
select product_id, on_hand, reserved, created_at, version
from inventory_projections
where product_id = ?`

	var model inventoryProjectionModel
	err := db.client.QueryRowContext(ctx, query, id).Scan(
		&model.ProductID,
		&model.OnHand,
		&model.Reserved,
		&model.CreatedAt,
		&model.Version,
	)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return inventory.Inventory{}, apperror.ErrNotFound
	case err != nil:
		return inventory.Inventory{}, fmt.Errorf("get inventory projection %q: %w", id, err)
	}

	value, err := model.toDomain()
	if err != nil {
		return inventory.Inventory{}, fmt.Errorf("convert inventory projection %q: %w", id, err)
	}

	return value, nil
}

func (db InventoryProjectionDatabase) List(ctx context.Context) ([]inventory.Inventory, error) {
	const query = `
select product_id, on_hand, reserved, created_at, version
from inventory_projections
order by created_at desc, product_id asc`

	rows, err := db.client.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list inventory projections: %w", err)
	}
	defer rows.Close()

	inventories := make([]inventory.Inventory, 0)
	for rows.Next() {
		var model inventoryProjectionModel
		if err := rows.Scan(&model.ProductID, &model.OnHand, &model.Reserved, &model.CreatedAt, &model.Version); err != nil {
			return nil, fmt.Errorf("scan inventory projection: %w", err)
		}

		value, err := model.toDomain()
		if err != nil {
			return nil, fmt.Errorf("convert inventory projection %q: %w", model.ProductID, err)
		}

		inventories = append(inventories, value)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate inventory projections: %w", err)
	}

	return inventories, nil
}

func (db InventoryProjectionDatabase) Save(ctx context.Context, value inventory.Inventory) error {
	const query = `
insert into inventory_projections (product_id, on_hand, reserved, created_at, version)
values (?, ?, ?, ?, ?)
on conflict (product_id) do update set
	on_hand = excluded.on_hand,
	reserved = excluded.reserved,
	created_at = excluded.created_at,
	version = excluded.version`

	model := toInventoryProjectionModel(value)

	_, err := db.client.ExecContext(ctx, query,
		model.ProductID,
		model.OnHand,
		model.Reserved,
		model.CreatedAt,
		model.Version,
	)
	if err != nil {
		return fmt.Errorf("save inventory projection %q: %w", value.ProductID, err)
	}

	return nil
}
