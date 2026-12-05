package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain/order"
)

var _ application.OrderProjectionRepository = (*OrderProjectionDatabase)(nil)

type OrderProjectionDatabase struct {
	client *Client
}

func NewOrderProjectionDatabase(client *Client) *OrderProjectionDatabase {
	return &OrderProjectionDatabase{
		client: client,
	}
}

func (db OrderProjectionDatabase) GetByID(ctx context.Context, id string) (order.Order, error) {
	const query = `
select id, status, items, created_at, completed_at, cancelled_at, version
from order_projections
where id = ?`

	var model orderProjectionModel
	err := db.client.QueryRowContext(ctx, query, id).Scan(
		&model.ID,
		&model.Status,
		&model.Items,
		&model.CreatedAt,
		&model.CompletedAt,
		&model.CancelledAt,
		&model.Version,
	)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return order.Order{}, apperror.ErrNotFound
	case err != nil:
		return order.Order{}, fmt.Errorf("get order projection %q: %w", id, err)
	}

	value, err := model.toDomain()
	if err != nil {
		return order.Order{}, fmt.Errorf("convert order projection %q: %w", id, err)
	}

	return value, nil
}

func (db OrderProjectionDatabase) Save(ctx context.Context, value order.Order) error {
	const query = `
insert into order_projections (id, status, items, created_at, completed_at, cancelled_at, version)
values (?, ?, ?, ?, ?, ?, ?)
on conflict (id) do update set
	status = excluded.status,
	items = excluded.items,
	created_at = excluded.created_at,
	completed_at = excluded.completed_at,
	cancelled_at = excluded.cancelled_at,
	version = excluded.version`

	model, err := toOrderProjectionModel(value)
	if err != nil {
		return fmt.Errorf("convert order projection %q: %w", value.ID, err)
	}

	_, err = db.client.ExecContext(ctx, query,
		model.ID,
		model.Status,
		model.Items,
		model.CreatedAt,
		model.CompletedAt,
		model.CancelledAt,
		model.Version,
	)
	if err != nil {
		return fmt.Errorf("save order projection %q: %w", value.ID, err)
	}

	return nil
}
