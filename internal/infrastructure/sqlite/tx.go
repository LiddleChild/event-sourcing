package sqlite

import (
	"context"
	"database/sql"

	"github.com/LiddleChild/event-soucing/internal/application"
)

var _ application.Atomic = (*Client)(nil)

type txContextKey struct{}

func (c *Client) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := c.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	ctx = context.WithValue(ctx, txContextKey{}, tx)
	if err := fn(ctx); err != nil {
		return err
	}

	return tx.Commit()
}

func (c *Client) TxFromContext(ctx context.Context) *sql.Tx {
	return ctx.Value(txContextKey{}).(*sql.Tx)
}
