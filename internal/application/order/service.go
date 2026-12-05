package order

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain"
	"github.com/LiddleChild/event-soucing/internal/domain/inventory"
	"github.com/LiddleChild/event-soucing/internal/domain/order"
)

type Service struct {
	atomic         application.Atomic
	eventRepo      application.EventRepository
	productRepo    application.ProductRepository
	eventPublisher application.EventPublisher
	orderRepo      application.OrderProjectionRepository
}

func NewService(
	atomic application.Atomic,
	eventRepo application.EventRepository,
	productRepo application.ProductRepository,
	eventPublisher application.EventPublisher,
	orderRepo application.OrderProjectionRepository,
) Service {
	return Service{
		atomic:         atomic,
		eventRepo:      eventRepo,
		productRepo:    productRepo,
		eventPublisher: eventPublisher,
		orderRepo:      orderRepo,
	}
}

type CreateCommand struct {
	Items []CreateOrderItem
}

type CreateOrderItem struct {
	ProductID string
	Quantity  uint
}

func (svc Service) Create(ctx context.Context, cmd CreateCommand) (order.Order, error) {
	inventories := make([]inventory.Inventory, 0)
	items := make([]order.OrderItem, 0, len(cmd.Items))
	for _, item := range cmd.Items {
		p, err := svc.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			return order.Order{}, err
		}

		events, err := svc.eventRepo.ListByID(ctx, domain.AggregateTypeInventory, p.ID)
		if err != nil {
			return order.Order{}, err
		}

		i, err := inventory.New().
			Rehydrate(events...).
			Reserve(item.Quantity)
		if err != nil {
			return order.Order{}, fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err)
		}

		inventories = append(inventories, i)

		items = append(items, order.OrderItem{
			ProductID:    p.ID,
			ProductSKU:   p.SKU,
			ProductName:  p.Name,
			ProductPrice: p.Price,
			Quantity:     item.Quantity,
		})
	}

	o, err := order.Create(order.CreateCommand{Items: items})
	if err != nil {
		return order.Order{}, fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err)
	}

	err = svc.atomic.Do(ctx, func(ctx context.Context) error {
		for _, inventory := range inventories {
			err := svc.eventRepo.Append(ctx, inventory.Version, inventory.Events())
			if err != nil {
				return err
			}
		}

		return svc.eventRepo.Append(ctx, o.Version, o.Events())
	})
	if err != nil {
		return order.Order{}, err
	}

	for _, inventory := range inventories {
		for _, event := range inventory.Events() {
			if err := svc.eventPublisher.Publish(ctx, event); err != nil {
				return order.Order{}, err
			}
		}
	}
	for _, event := range o.Events() {
		if err := svc.eventPublisher.Publish(ctx, event); err != nil {
			return order.Order{}, err
		}
	}

	return o, nil
}

func (svc Service) List(ctx context.Context) ([]order.Order, error) {
	events, err := svc.eventRepo.ListAll(ctx, domain.AggregateTypeOrder)
	switch {
	case err != nil:
		return nil, err
	case len(events) == 0:
		return nil, apperror.ErrNotFound
	}

	orderMaps := make(map[string]order.Order)
	for _, event := range events {
		o, ok := orderMaps[event.AggregateID()]
		if !ok {
			o = order.New()
		}

		o = o.Apply(event)
		o.Version++

		orderMaps[event.AggregateID()] = o
	}

	return slices.SortedFunc(maps.Values(orderMaps), func(a, b order.Order) int {
		return b.CreatedAt.Compare(a.CreatedAt)
	}), nil
}

func (svc Service) GetByID(ctx context.Context, id string) (order.Order, error) {
	events, err := svc.eventRepo.ListByID(ctx, domain.AggregateTypeOrder, id)
	switch {
	case err != nil:
		return order.Order{}, err
	case len(events) == 0:
		return order.Order{}, apperror.ErrNotFound
	}

	o := order.New()
	for _, event := range events {
		o = o.Apply(event)
		o.Version++
	}

	return o, nil
}

func (svc Service) CancelByID(ctx context.Context, id string) (order.Order, error) {
	o, err := svc.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, err
	}

	inventories := make([]inventory.Inventory, 0, len(o.Items))
	for _, item := range o.Items {
		events, err := svc.eventRepo.ListByID(ctx, domain.AggregateTypeInventory, item.ProductID)
		if err != nil {
			return order.Order{}, err
		}

		i, err := inventory.New().
			Rehydrate(events...).
			Release(item.Quantity)
		if err != nil {
			return order.Order{}, fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err)
		}

		inventories = append(inventories, i)
	}

	o, err = o.Cancel()
	if err != nil {
		return order.Order{}, fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err)
	}

	err = svc.atomic.Do(ctx, func(ctx context.Context) error {
		for _, inventory := range inventories {
			if err := svc.eventRepo.Append(ctx, inventory.Version, inventory.Events()); err != nil {
				return err
			}
		}

		return svc.eventRepo.Append(ctx, o.Version, o.Events())
	})
	if err != nil {
		return order.Order{}, err
	}

	for _, inventory := range inventories {
		for _, event := range inventory.Events() {
			if err := svc.eventPublisher.Publish(ctx, event); err != nil {
				return order.Order{}, err
			}
		}
	}

	for _, event := range o.Events() {
		if err := svc.eventPublisher.Publish(ctx, event); err != nil {
			return order.Order{}, err
		}
	}

	return o, nil
}

func (svc Service) CompleteByID(ctx context.Context, id string) (order.Order, error) {
	o, err := svc.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, err
	}

	inventories := make([]inventory.Inventory, 0, len(o.Items))
	for _, item := range o.Items {
		events, err := svc.eventRepo.ListByID(ctx, domain.AggregateTypeInventory, item.ProductID)
		if err != nil {
			return order.Order{}, err
		}

		i, err := inventory.New().
			Rehydrate(events...).
			Deduct(item.Quantity)
		if err != nil {
			return order.Order{}, fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err)
		}

		inventories = append(inventories, i)
	}

	o, err = o.Complete()
	if err != nil {
		return order.Order{}, fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err)
	}

	err = svc.atomic.Do(ctx, func(ctx context.Context) error {
		for _, inventory := range inventories {
			if err := svc.eventRepo.Append(ctx, inventory.Version, inventory.Events()); err != nil {
				return err
			}
		}

		return svc.eventRepo.Append(ctx, o.Version, o.Events())
	})
	if err != nil {
		return order.Order{}, err
	}

	for _, inventory := range inventories {
		for _, event := range inventory.Events() {
			if err := svc.eventPublisher.Publish(ctx, event); err != nil {
				return order.Order{}, err
			}
		}
	}

	for _, event := range o.Events() {
		if err := svc.eventPublisher.Publish(ctx, event); err != nil {
			return order.Order{}, err
		}
	}

	return o, nil
}

func (svc Service) ConsumeEvent(ctx context.Context, event domain.Event) error {
	o, err := svc.orderRepo.GetByID(ctx, event.AggregateID())
	switch {
	case errors.Is(err, apperror.ErrNotFound):
		o = order.New()
	case err != nil:
		return err
	}

	return svc.orderRepo.Save(ctx, o.Rehydrate(event))
}
