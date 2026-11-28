package order

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain/order"
)

type Service struct {
	eventRepo   application.OrderEventRepository
	productRepo application.ProductRepository
}

func NewService(
	eventRepo application.OrderEventRepository,
	productRepo application.ProductRepository,
) Service {
	return Service{
		eventRepo:   eventRepo,
		productRepo: productRepo,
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
	items := make([]order.OrderItem, 0, len(cmd.Items))

	for _, item := range cmd.Items {
		p, err := svc.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			return order.Order{}, err
		}

		items = append(items, order.OrderItem{
			ProductID:    p.ID,
			ProductSKU:   p.SKU,
			ProductName:  p.Name,
			ProductPrice: p.Price,
			Quantity:     item.Quantity,
		})
	}

	o, err := order.Create(order.CreateCommand{
		Items: items,
	})
	if err != nil {
		return order.Order{}, fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err)
	}

	if err := svc.eventRepo.Append(ctx, o.ID, o.Version, o.Events()); err != nil {
		return order.Order{}, err
	}

	return o, nil
}

func (svc Service) List(ctx context.Context) ([]order.Order, error) {
	events, err := svc.eventRepo.ListAll(ctx)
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
	events, err := svc.eventRepo.ListByID(ctx, id)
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

	o, err = o.Cancel()
	if err != nil {
		return order.Order{}, fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err)
	}

	if err := svc.eventRepo.Append(ctx, o.ID, o.Version, o.Events()); err != nil {
		return order.Order{}, err
	}

	return o, nil
}

func (svc Service) CompleteByID(ctx context.Context, id string) (order.Order, error) {
	o, err := svc.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, err
	}

	o, err = o.Complete()
	if err != nil {
		return order.Order{}, fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err)
	}

	if err := svc.eventRepo.Append(ctx, o.ID, o.Version, o.Events()); err != nil {
		return order.Order{}, err
	}

	return o, nil
}
