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
		return unmarshalDomainEvent[domainorder.OrderCreatedEvent](model.Data)

	case (domainorder.OrderCancelledEvent{}).Name():
		return unmarshalDomainEvent[domainorder.OrderCancelledEvent](model.Data)

	case (domainorder.OrderCompletedEvent{}).Name():
		return unmarshalDomainEvent[domainorder.OrderCompletedEvent](model.Data)

	case (domaininventory.InventoryCreatedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryCreatedEvent](model.Data)

	case (domaininventory.InventoryReservedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryReservedEvent](model.Data)

	case (domaininventory.InventoryReceivedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryReceivedEvent](model.Data)

	case (domaininventory.InventoryReleasedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryReleasedEvent](model.Data)

	case (domaininventory.InventoryDeductedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryDeductedEvent](model.Data)

	default:
		return nil, fmt.Errorf("unknown event %q", model.EventName)
	}
}

func unmarshalDomainEvent[E domain.Event](data string) (domain.Event, error) {
	var event E
	if err := json.Unmarshal([]byte(data), &event); err != nil {
		return nil, fmt.Errorf("decode %q event: %w", event.Name(), err)
	}
	return event, nil
}
