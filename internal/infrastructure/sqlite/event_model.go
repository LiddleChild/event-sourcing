package sqlite

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/LiddleChild/event-soucing/internal/domain"
	domaininventory "github.com/LiddleChild/event-soucing/internal/domain/inventory"
	domainorder "github.com/LiddleChild/event-soucing/internal/domain/order"
	"github.com/segmentio/ksuid"
)

type eventModel struct {
	ID            string
	AggregateType string
	AggregateID   string
	Version       uint
	EventName     string
	Data          string
	OccurredAt    time.Time
	RecordedAt    time.Time
}

func toEventModel(version uint, event domain.Event, recordedAt time.Time) (eventModel, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return eventModel{}, fmt.Errorf("marshal event %q: %w", event.Name(), err)
	}

	return eventModel{
		ID:            ksuid.New().String(),
		AggregateType: event.AggregateType(),
		AggregateID:   event.AggregateID(),
		Version:       version,
		EventName:     event.Name(),
		Data:          string(data),
		OccurredAt:    event.OccurredAt().UTC(),
		RecordedAt:    recordedAt,
	}, nil
}

func (model eventModel) toDomain() (domain.Event, error) {
	switch model.EventName {
	case (domainorder.OrderCreatedEvent{}).Name():
		var event domainorder.OrderCreatedEvent
		if err := json.Unmarshal([]byte(model.Data), &event); err != nil {
			return nil, fmt.Errorf("decode %q event: %w", model.EventName, err)
		}
		return event, nil

	case (domainorder.OrderCancelledEvent{}).Name():
		var event domainorder.OrderCancelledEvent
		if err := json.Unmarshal([]byte(model.Data), &event); err != nil {
			return nil, fmt.Errorf("decode %q event: %w", model.EventName, err)
		}
		return event, nil

	case (domainorder.OrderCompletedEvent{}).Name():
		var event domainorder.OrderCompletedEvent
		if err := json.Unmarshal([]byte(model.Data), &event); err != nil {
			return nil, fmt.Errorf("decode %q event: %w", model.EventName, err)
		}
		return event, nil

	case (domaininventory.InventoryCreatedEvent{}).Name():
		var event domaininventory.InventoryCreatedEvent
		if err := json.Unmarshal([]byte(model.Data), &event); err != nil {
			return nil, fmt.Errorf("decode %q event: %w", model.EventName, err)
		}
		return event, nil

	default:
		return nil, fmt.Errorf("unknown event %q", model.EventName)
	}
}
