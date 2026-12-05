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

func (db OrderProjectionDatabase) List(ctx context.Context) ([]order.Order, error) {
	const query = `
select id, status, items, created_at, completed_at, cancelled_at, version
from order_projections
order by created_at desc, id asc`

	rows, err := db.client.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list order projections: %w", err)
	}
	defer rows.Close()

	orders := make([]order.Order, 0)
	for rows.Next() {
		var model orderProjectionModel
		if err := rows.Scan(
			&model.ID,
			&model.Status,
			&model.Items,
			&model.CreatedAt,
			&model.CompletedAt,
			&model.CancelledAt,
			&model.Version,
		); err != nil {
			return nil, fmt.Errorf("scan order projection: %w", err)
		}

		value, err := model.toDomain()
		if err != nil {
			return nil, fmt.Errorf("convert order projection %q: %w", model.ID, err)
		}

		orders = append(orders, value)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order projections: %w", err)
	}

	return orders, nil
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
