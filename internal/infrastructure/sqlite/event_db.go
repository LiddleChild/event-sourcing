package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain"
)

var _ application.EventRepository = (*EventDatabase)(nil)

type EventDatabase struct {
	client *sql.DB
}

func NewEventDatabase(client *sql.DB) *EventDatabase {
	return &EventDatabase{client: client}
}

func (db EventDatabase) Append(ctx context.Context, currentVersion uint, events []domain.Event) error {
	if len(events) == 0 {
		return nil
	}

	aggregateType := events[0].AggregateType()
	aggregateID := events[0].AggregateID()
	for _, event := range events[1:] {
		if event.AggregateType() != aggregateType || event.AggregateID() != aggregateID {
			return fmt.Errorf("append events for multiple aggregates in one batch")
		}
	}

	const currentVersionQuery = `
select coalesce(max(version), 0)
from events
where aggregate_type = ? and aggregate_id = ?`

	const insertQuery = `
insert into events (id, aggregate_type, aggregate_id, version, event_name, data, occurred_at, recorded_at)
values (?, ?, ?, ?, ?, ?, ?, ?)
`

	tx, err := db.client.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin event append transaction: %w", err)
	}
	defer tx.Rollback()

	var storedVersion uint
	if err := tx.QueryRowContext(ctx, currentVersionQuery, aggregateType, aggregateID).Scan(&storedVersion); err != nil {
		return fmt.Errorf("get version for %s aggregate %q: %w", aggregateType, aggregateID, err)
	}

	if storedVersion != currentVersion {
		return fmt.Errorf("append events for %s aggregate %q: version conflict (expected %d, stored %d)", aggregateType, aggregateID, currentVersion, storedVersion)
	}

	stmt, err := tx.PrepareContext(ctx, insertQuery)
	if err != nil {
		return fmt.Errorf("prepare event append: %w", err)
	}
	defer stmt.Close()

	version := currentVersion + 1
	recordedAt := time.Now().UTC()

	for _, event := range events {
		model, err := toEventModel(version, event, recordedAt)
		if err != nil {
			return err
		}

		_, err = stmt.ExecContext(ctx,
			model.ID,
			model.AggregateType,
			model.AggregateID,
			model.Version,
			model.EventName,
			model.Data,
			model.OccurredAt.Format(time.RFC3339Nano),
			model.RecordedAt.Format(time.RFC3339Nano),
		)
		if err != nil {
			return fmt.Errorf("append event %q at version %d: %w", model.EventName, version, err)
		}

		version++
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit event append transaction: %w", err)
	}

	return nil
}

func (db EventDatabase) ListByID(ctx context.Context, aggregateType string, aggregateID string) ([]domain.Event, error) {
	const query = `
select event_name, data
from events
where aggregate_type = ? and aggregate_id = ?
order by version asc`

	rows, err := db.client.QueryContext(ctx, query, aggregateType, aggregateID)
	if err != nil {
		return nil, fmt.Errorf("load events for %s aggregate %q: %w", aggregateType, aggregateID, err)
	}
	defer rows.Close()

	events := make([]domain.Event, 0)
	for rows.Next() {
		var model eventModel
		if err := rows.Scan(&model.EventName, &model.Data); err != nil {
			return nil, fmt.Errorf("scan event for %s aggregate %q: %w", aggregateType, aggregateID, err)
		}

		event, err := model.toDomain()
		if err != nil {
			return nil, fmt.Errorf("event for %s aggregate %q: %w", aggregateType, aggregateID, err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events for %s aggregate %q: %w", aggregateType, aggregateID, err)
	}

	return events, nil
}

func (db EventDatabase) ListAll(ctx context.Context, aggregateType string) ([]domain.Event, error) {
	const query = `
select event_name, data
from events
where aggregate_type = ?
order by aggregate_id asc, version asc`

	rows, err := db.client.QueryContext(ctx, query, aggregateType)
	if err != nil {
		return nil, fmt.Errorf("load events for %s aggregates: %w", aggregateType, err)
	}
	defer rows.Close()

	events := make([]domain.Event, 0)
	for rows.Next() {
		var model eventModel
		if err := rows.Scan(&model.EventName, &model.Data); err != nil {
			return nil, fmt.Errorf("scan event for %s aggregates: %w", aggregateType, err)
		}

		event, err := model.toDomain()
		if err != nil {
			return nil, fmt.Errorf("event for %s aggregate: %w", aggregateType, err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events for %s aggregates: %w", aggregateType, err)
	}

	return events, nil
}
