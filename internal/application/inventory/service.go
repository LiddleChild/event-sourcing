package inventory

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain"
	"github.com/LiddleChild/event-soucing/internal/domain/inventory"
)

type Service struct {
	eventRepo      application.EventRepository
	inventoryRepo  application.InventoryProjectionRepository
	eventPublisher application.EventPublisher
}

func NewService(
	eventRepo application.EventRepository,
	inventoryRepo application.InventoryProjectionRepository,
	eventPublisher application.EventPublisher,
) Service {
	return Service{
		eventRepo:      eventRepo,
		inventoryRepo:  inventoryRepo,
		eventPublisher: eventPublisher,
	}
}

func (svc Service) List(ctx context.Context) ([]inventory.Inventory, error) {
	events, err := svc.eventRepo.ListAll(ctx, domain.AggregateTypeInventory)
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

func (svc Service) Receive(ctx context.Context, cmd ReceivedCommand) error {
	events, err := svc.eventRepo.ListByID(ctx, domain.AggregateTypeInventory, cmd.ProductID)
	if err != nil {
		return err
	}

	i := inventory.
		Rehydrate(events...).
		Receive(cmd.Amount)

	if err := svc.eventRepo.Append(ctx, i.Version, i.Events()); err != nil {
		return err
	}

	for _, event := range i.Events() {
		if err := svc.eventPublisher.Publish(ctx, event); err != nil {
			return err
		}
	}

	return nil
}

func (svc Service) ConsumeEvent(ctx context.Context, event domain.Event) error {
	i, err := svc.inventoryRepo.GetByID(ctx, event.AggregateID())
	switch {
	case errors.Is(err, apperror.ErrNotFound):
		i = inventory.New()
	case err != nil:
		return err
	}

	i = i.Apply(event)
	i.Version++

	return svc.inventoryRepo.Save(ctx, i)
}
