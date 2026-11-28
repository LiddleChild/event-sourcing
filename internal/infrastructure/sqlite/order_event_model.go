package sqlite

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain"
	domainorder "github.com/LiddleChild/event-soucing/internal/domain/order"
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

func (model orderEventModel) toDomain() (domain.Event, error) {
	switch model.EventName {
	case (domainorder.OrderCreatedEvent{}).Name():
		var event domainorder.OrderCreatedEvent
		if err := json.Unmarshal([]byte(model.Data), &event); err != nil {
			return nil, fmt.Errorf("decode %q order event: %w", model.EventName, err)
		}
		return event, nil

	case (domainorder.OrderCancelledEvent{}).Name():
		var event domainorder.OrderCancelledEvent
		if err := json.Unmarshal([]byte(model.Data), &event); err != nil {
			return nil, fmt.Errorf("decode %q order event: %w", model.EventName, err)
		}
		return event, nil

	case (domainorder.OrderCompletedEvent{}).Name():
		var event domainorder.OrderCompletedEvent
		if err := json.Unmarshal([]byte(model.Data), &event); err != nil {
			return nil, fmt.Errorf("decode %q order event: %w", model.EventName, err)
		}
		return event, nil

	default:
		return nil, fmt.Errorf("unknown order event %q", model.EventName)
	}
}
