// Package service is order's use-case layer. It is the concrete proof of the
// README's cross-module rule: to read product data, this package depends on
// product's Service port (productsvc.Service) — the use-case interface that
// module composes and exposes — and never on product's Repository or its
// postgres adapter. That keeps product's own business rules (soft-delete
// filtering, future authorization, etc.) impossible to bypass from here.
package service

import (
	"context"

	"template-cleanarch-go-v1/internal/modules/order/entity"
	productsvc "template-cleanarch-go-v1/internal/modules/product/service"
	apperrors "template-cleanarch-go-v1/internal/pkg/errors"
	"template-cleanarch-go-v1/internal/pkg/errors/codes"
)

// Repository is the port this use case needs from persistence — deliberately
// narrow, same convention as product/service.Repository.
type Repository interface {
	Create(ctx context.Context, order entity.Order) error
	GetByID(ctx context.Context, id string) (entity.Order, error)
	List(ctx context.Context) ([]entity.Order, error)
	Delete(ctx context.Context, id string) error
}

// Service is the port the delivery layer depends on.
type Service interface {
	Create(ctx context.Context, productID string, quantity int) (entity.Order, error)
	GetByID(ctx context.Context, id string) (entity.Order, error)
	List(ctx context.Context) ([]entity.Order, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo     Repository
	products productsvc.Service
}

func New(repo Repository, products productsvc.Service) Service {
	return &service{repo: repo, products: products}
}

// Create looks up the product through product's Service port, snapshots its
// name/price onto the order, and validates the quantity before persisting.
func (s *service) Create(ctx context.Context, productID string, quantity int) (entity.Order, error) {
	product, err := s.products.GetByID(ctx, productID)
	if err != nil {
		// product.Service already returns an *AppError (e.g. NOT_FOUND) —
		// propagate it as-is instead of flattening it to INTERNAL.
		return entity.Order{}, err
	}

	order, err := entity.NewOrder(product.ID, string(product.Name), int64(product.Price), quantity)
	if err != nil {
		return entity.Order{}, apperrors.NewInvalidInput("data pesanan tidak valid", err)
	}
	if err := s.repo.Create(ctx, order); err != nil {
		return entity.Order{}, apperrors.Wrap(codes.INTERNAL, "gagal membuat pesanan", err)
	}
	return order, nil
}

func (s *service) GetByID(ctx context.Context, id string) (entity.Order, error) {
	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return entity.Order{}, apperrors.Wrap(codes.INTERNAL, "gagal mengambil pesanan", err)
	}
	return order, nil
}

func (s *service) List(ctx context.Context) ([]entity.Order, error) {
	orders, err := s.repo.List(ctx)
	if err != nil {
		return nil, apperrors.Wrap(codes.INTERNAL, "gagal mengambil daftar pesanan", err)
	}
	return orders, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperrors.Wrap(codes.INTERNAL, "gagal menghapus pesanan", err)
	}
	return nil
}
