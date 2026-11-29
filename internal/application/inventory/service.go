package inventory

import (
	"context"
	"maps"
	"slices"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain/inventory"
)

type Service struct {
	eventRepo application.EventRepository
}

func NewService(eventRepo application.EventRepository) Service {
	return Service{
		eventRepo: eventRepo,
	}
}

func (svc Service) List(ctx context.Context) ([]inventory.Inventory, error) {
	events, err := svc.eventRepo.ListAll(ctx, "inventory")
	switch {
	case err != nil:
		return nil, err
	case len(events) == 0:
		return nil, apperror.ErrNotFound
	}

	inventoryMaps := make(map[string]inventory.Inventory)
	for _, event := range events {
		i, ok := inventoryMaps[event.AggregateID()]
		if !ok {
			i = inventory.New()
		}

		i = i.Apply(event)
		i.Version++

		inventoryMaps[event.AggregateID()] = i
	}

	return slices.SortedFunc(maps.Values(inventoryMaps), func(a, b inventory.Inventory) int {
		return b.CreatedAt.Compare(a.CreatedAt)
	}), nil
}

type ReceivedCommand struct {
	ProductID string
	Amount    uint
}

func (svc Service) Received(ctx context.Context, cmd ReceivedCommand) error {
	events, err := svc.eventRepo.ListByID(ctx, "inventory", cmd.ProductID)
	if err != nil {
		return err
	}

	i := inventory.
		Rehydrate(events...).
		Receive(cmd.Amount)

	return svc.eventRepo.Append(ctx, i.Version, i.Events())
}
