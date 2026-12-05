package product

import (
	"context"
	"errors"
	"fmt"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain/inventory"
	"github.com/LiddleChild/event-soucing/internal/domain/product"
	"github.com/shopspring/decimal"
)

type Service struct {
	eventRepo      application.EventRepository
	productRepo    application.ProductRepository
	eventPublisher application.EventPublisher
}

func NewService(
	eventRepo application.EventRepository,
	productRepo application.ProductRepository,
	eventPublisher application.EventPublisher,
) Service {
	return Service{
		eventRepo:      eventRepo,
		productRepo:    productRepo,
		eventPublisher: eventPublisher,
	}
}

type CreateCommand struct {
	SKU         string
	Name        string
	Description string
	Price       uint64
}

func (svc Service) Create(ctx context.Context, cmd CreateCommand) (product.Product, error) {
	p := product.Create(product.CreateCommand{
		SKU:         cmd.SKU,
		Name:        cmd.Name,
		Description: cmd.Description,
		Price:       decimal.New(int64(cmd.Price), -2),
	})

	_, err := svc.productRepo.GetBySKU(ctx, p.SKU)
	switch {
	case errors.Is(err, apperror.ErrNotFound):
		// continue
	case err != nil:
		return product.Product{}, err
	default:
		// found
		return product.Product{}, fmt.Errorf("%w: product with sku already exists", apperror.ErrInvalidInput)
	}

	if err := svc.productRepo.Create(ctx, p); err != nil {
		return product.Product{}, err
	}

	i := inventory.Create(p.ID)

	if err := svc.eventRepo.Append(ctx, i.Version, i.Events()); err != nil {
		return product.Product{}, err
	}

	for _, event := range i.Events() {
		if err := svc.eventPublisher.Publish(ctx, event); err != nil {
			return product.Product{}, err
		}
	}

	return p, nil
}

func (svc Service) List(ctx context.Context) ([]product.Product, error) {
	return svc.productRepo.List(ctx)
}

func (svc Service) GetByID(ctx context.Context, id string) (product.Product, error) {
	return svc.productRepo.GetByID(ctx, id)
}

type UpdateCommand struct {
	SKU         string
	Name        string
	Description string
	Price       uint64
}

func (svc Service) UpdateByID(ctx context.Context, id string, cmd UpdateCommand) error {
	p, err := svc.productRepo.GetBySKU(ctx, cmd.SKU)
	if err != nil {
		return err
	}

	p = p.Update(product.UpdateCommand{
		SKU:         cmd.SKU,
		Name:        cmd.Name,
		Description: cmd.Description,
		Price:       decimal.New(int64(cmd.Price), -2),
	})

	return svc.productRepo.UpdateByID(ctx, p)
}

func (svc Service) DeleteByID(ctx context.Context, id string) error {
	return svc.productRepo.DeleteByID(ctx, id)
}
