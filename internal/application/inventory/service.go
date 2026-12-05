package inventory

import (
	"context"
	"errors"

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
	return svc.inventoryRepo.List(ctx)
}

func (svc Service) GetByID(ctx context.Context, id string) (inventory.Inventory, error) {
	return svc.inventoryRepo.GetByID(ctx, id)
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

	i := inventory.New().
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

	return svc.inventoryRepo.Save(ctx, i.Rehydrate(event))
}
