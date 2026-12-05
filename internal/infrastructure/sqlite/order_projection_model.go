package sqlite

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain/order"
)

type orderProjectionModel struct {
	ID          string
	Status      string
	Items       string
	CreatedAt   string
	CompletedAt *string
	CancelledAt *string
	Version     uint
}

func toOrderProjectionModel(value order.Order) (orderProjectionModel, error) {
	items, err := json.Marshal(value.Items)
	if err != nil {
		return orderProjectionModel{}, fmt.Errorf("marshal items: %w", err)
	}

	model := orderProjectionModel{
		ID:        value.ID,
		Status:    string(value.Status),
		Items:     string(items),
		CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano),
		Version:   value.Version,
	}

	if value.CompletedAt != nil {
		completedAt := value.CompletedAt.UTC().Format(time.RFC3339Nano)
		model.CompletedAt = &completedAt
	}

	if value.CancelledAt != nil {
		cancelledAt := value.CancelledAt.UTC().Format(time.RFC3339Nano)
		model.CancelledAt = &cancelledAt
	}

	return model, nil
}

func (model orderProjectionModel) toDomain() (order.Order, error) {
	var items []order.OrderItem
	if err := json.Unmarshal([]byte(model.Items), &items); err != nil {
		return order.Order{}, fmt.Errorf("unmarshal items: %w", err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, model.CreatedAt)
	if err != nil {
		return order.Order{}, fmt.Errorf("parse created_at: %w", err)
	}

	completedAt, err := parseOptionalTime(model.CompletedAt)
	if err != nil {
		return order.Order{}, fmt.Errorf("parse completed_at: %w", err)
	}

	cancelledAt, err := parseOptionalTime(model.CancelledAt)
	if err != nil {
		return order.Order{}, fmt.Errorf("parse cancelled_at: %w", err)
	}

	return order.Order{
		ID:          model.ID,
		Status:      order.OrderStatus(model.Status),
		Items:       items,
		CreatedAt:   createdAt,
		CompletedAt: completedAt,
		CancelledAt: cancelledAt,
		Version:     model.Version,
	}, nil
}

func parseOptionalTime(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339Nano, *value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}
