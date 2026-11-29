package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain/product"
)

var _ application.ProductRepository = (*ProductDatabase)(nil)

type ProductDatabase struct {
	client *Client
}

func NewProductDatabase(client *Client) *ProductDatabase {
	return &ProductDatabase{client: client}
}

func (db ProductDatabase) Create(ctx context.Context, product product.Product) error {
	const query = `
INSERT INTO products (id, sku, name, description, price, created_at)
VALUES (?, ?, ?, ?, ?, ?)
`

	model := toProductModel(product)

	_, err := db.client.ExecContext(ctx, query,
		model.ID,
		model.SKU,
		model.Name,
		model.Description,
		model.Price,
		model.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create product %q: %w", model.ID, err)
	}
	return nil
}

func (db ProductDatabase) List(ctx context.Context) ([]product.Product, error) {
	const query = `
select id, sku, name, description, price, created_at
from products
order by created_at, id
`

	rows, err := db.client.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]product.Product, 0)
	for rows.Next() {
		var model productModel
		if err := rows.Scan(
			&model.ID,
			&model.SKU,
			&model.Name,
			&model.Description,
			&model.Price,
			&model.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan listed product: %w", err)
		}

		value, err := model.toDomain()
		if err != nil {
			return nil, err
		}

		products = append(products, value)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (db ProductDatabase) GetBySKU(ctx context.Context, sku string) (product.Product, error) {
	query := `
select id, sku, name, description, price, created_at
from products
where sku = ?
`

	var model productModel
	err := db.client.QueryRowContext(ctx, query, sku).Scan(
		&model.ID,
		&model.SKU,
		&model.Name,
		&model.Description,
		&model.Price,
		&model.CreatedAt,
	)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return product.Product{}, apperror.ErrNotFound
	case err != nil:
		return product.Product{}, err
	}

	return model.toDomain()
}

func (db ProductDatabase) GetByID(ctx context.Context, id string) (product.Product, error) {
	query := `
select id, sku, name, description, price, created_at
from products
where id = ?
`

	var model productModel
	err := db.client.QueryRowContext(ctx, query, id).Scan(
		&model.ID,
		&model.SKU,
		&model.Name,
		&model.Description,
		&model.Price,
		&model.CreatedAt,
	)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return product.Product{}, apperror.ErrNotFound
	case err != nil:
		return product.Product{}, err
	}

	return model.toDomain()
}

func (db ProductDatabase) UpdateByID(ctx context.Context, product product.Product) error {
	const query = `
update products
set
	sku = ?,
	name = ?,
	description = ?,
	price = ?
where id = ?
`

	model := toProductModel(product)

	result, err := db.client.ExecContext(
		ctx, query,
		model.SKU,
		model.Name,
		model.Description,
		model.Price,
		model.ID,
	)
	if err != nil {
		return fmt.Errorf("update product %q: %w", model.ID, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated product %q: %w", model.ID, err)
	}

	if rows == 0 {
		return apperror.ErrNotFound
	}

	return nil
}

func (db ProductDatabase) DeleteByID(ctx context.Context, id string) error {
	const query = `
delete from products
where id = ?
`

	result, err := db.client.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete product %q: %w", id, err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted product %q: %w", id, err)
	}
	if rows == 0 {
		return apperror.ErrNotFound
	}

	return nil
}
