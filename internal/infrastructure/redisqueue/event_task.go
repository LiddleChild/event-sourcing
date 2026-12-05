package redisqueue

import (
	"encoding/json"
	"fmt"

	"github.com/LiddleChild/event-soucing/internal/domain"
	"github.com/hibiken/asynq"

	domaininventory "github.com/LiddleChild/event-soucing/internal/domain/inventory"
	domainorder "github.com/LiddleChild/event-soucing/internal/domain/order"
)

const (
	TaskNameEvent = "event"

	taskHeaderEventName = "eventName"
)

func toEventTask(event domain.Event) (*asynq.Task, error) {
	body, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}

	return asynq.NewTaskWithHeaders(
		TaskNameEvent,
		body,
		map[string]string{
			taskHeaderEventName: event.Name(),
		},
	), nil
}

func toDomainEvent(task *asynq.Task) (domain.Event, error) {
	eventName := task.Headers()[taskHeaderEventName]

	switch eventName {
	case (domainorder.OrderCreatedEvent{}).Name():
		return unmarshalDomainEvent[domainorder.OrderCreatedEvent](task.Payload())

	case (domainorder.OrderCancelledEvent{}).Name():
		return unmarshalDomainEvent[domainorder.OrderCancelledEvent](task.Payload())

	case (domainorder.OrderCompletedEvent{}).Name():
		return unmarshalDomainEvent[domainorder.OrderCompletedEvent](task.Payload())

	case (domaininventory.InventoryCreatedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryCreatedEvent](task.Payload())

	case (domaininventory.InventoryReservedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryReservedEvent](task.Payload())

	case (domaininventory.InventoryReceivedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryReceivedEvent](task.Payload())

	case (domaininventory.InventoryReleasedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryReleasedEvent](task.Payload())

	case (domaininventory.InventoryDeductedEvent{}).Name():
		return unmarshalDomainEvent[domaininventory.InventoryDeductedEvent](task.Payload())

	default:
		return nil, fmt.Errorf("unknown event %q", eventName)
	}
}

func unmarshalDomainEvent[E domain.Event](data []byte) (domain.Event, error) {
	var event E
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, fmt.Errorf("decode %q event: %w", event.Name(), err)
	}
	return event, nil
}
