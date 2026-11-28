package sqlite

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain"
	"github.com/segmentio/ksuid"
)

type orderEventModel struct {
	ID         string
	OrderID    string
	Version    uint
	EventName  string
	Data       string
	OccurredAt time.Time
	RecordedAt time.Time
}

func toOrderModel(orderID string, version uint, event domain.Event, recordedAt time.Time) (orderEventModel, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return orderEventModel{}, fmt.Errorf("marshal order event %q: %w", event.Name(), err)
	}

	return orderEventModel{
		ID:         ksuid.New().String(),
		OrderID:    orderID,
		Version:    version,
		EventName:  event.Name(),
		Data:       string(data),
		OccurredAt: event.OccurredAt().UTC(),
		RecordedAt: recordedAt,
	}, nil
}
