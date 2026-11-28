package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain"
)

var _ application.OrderEventRepository = (*OrderEventDatabase)(nil)

type OrderEventDatabase struct {
	client *sql.DB
}

func NewOrderEventDatabase(client *sql.DB) *OrderEventDatabase {
	return &OrderEventDatabase{client: client}
}

func (db OrderEventDatabase) Append(ctx context.Context, orderID string, currentVersion uint, events []domain.Event) error {
	if len(events) == 0 {
		return nil
	}

	const currentVersionQuery = `
select coalesce(max(version), 0)
from order_events
where order_id = ?`

	const insertQuery = `
insert into order_events (id, order_id, version, event_name, data, occurred_at, recorded_at)
values (?, ?, ?, ?, ?, ?, ?)
`

	tx, err := db.client.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin order event append transaction: %w", err)
	}
	defer tx.Rollback()

	var storedVersion uint
	if err := tx.QueryRowContext(ctx, currentVersionQuery, orderID).Scan(&storedVersion); err != nil {
		return fmt.Errorf("get order version for order %q: %w", orderID, err)
	}

	if storedVersion != currentVersion {
		return fmt.Errorf("append order events for order %q: version conflict (expected %d, stored %d)", orderID, currentVersion, storedVersion)
	}

	stmt, err := tx.PrepareContext(ctx, insertQuery)
	if err != nil {
		return fmt.Errorf("prepare order event append: %w", err)
	}
	defer stmt.Close()

	version := currentVersion + 1
	recordedAt := time.Now().UTC()

	for _, event := range events {
		model, err := toOrderModel(orderID, version, event, recordedAt)
		if err != nil {
			return err
		}

		_, err = stmt.ExecContext(ctx,
			model.ID,
			model.OrderID,
			model.Version,
			model.EventName,
			model.Data,
			model.OccurredAt.Format(time.RFC3339Nano),
			model.RecordedAt.Format(time.RFC3339Nano),
		)
		if err != nil {
			return fmt.Errorf("append order event %q at version %d: %w", model.EventName, version, err)
		}

		version++
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit order event append transaction: %w", err)
	}

	return nil
}
