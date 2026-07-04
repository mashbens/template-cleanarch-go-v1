// Package service is the use-case layer: it owns the business logic AND the
// port (Repository interface) that persistence must satisfy.
//
// This is the one deliberate structural change from the older CRUD template:
// the repository package does NOT define its own interface for service to
// import. Instead service declares only the methods *it* needs, and the
// postgres adapter is checked against this interface with a compile-time
// assertion on the adapter's side (see repository/postgres/repository.go).
// That keeps the dependency arrow pointing inward — service compiles and
// unit-tests with zero knowledge of gorm/postgres — instead of outward
// toward the infrastructure package.
//
// If this module is later called from another module (cross-domain read),
// the other module must depend on this package's Service interface, never
// on Repository or on the postgres adapter directly — Repository is a
// private implementation detail of this use case, not a shared contract.
package service

import (
	"context"

	"template-cleanarch-go-v1/internal/modules/product/entity"
	apperrors "template-cleanarch-go-v1/internal/pkg/errors"
	"template-cleanarch-go-v1/internal/pkg/errors/codes"
)

// Repository is the port this use case needs from persistence. Deliberately
// narrow (interface segregation): add a method here only when a use case
// below actually needs it.
type Repository interface {
	Create(ctx context.Context, product entity.Product) error
	GetByID(ctx context.Context, id string) (entity.Product, error)
	List(ctx context.Context, filter entity.ListFilter) ([]entity.Product, error)
	Update(ctx context.Context, product entity.Product) error
	Delete(ctx context.Context, id string) error
}

// Service is the port the delivery layer (or another module) depends on.
type Service interface {
	Create(ctx context.Context, name string, price int64) (entity.Product, error)
	GetByID(ctx context.Context, id string) (entity.Product, error)
	List(ctx context.Context, filter entity.ListFilter) ([]entity.Product, error)
	Update(ctx context.Context, id string, name string, price int64) (entity.Product, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo Repository
}

func New(repo Repository) Service {
	return &service{repo: repo}
}

// Create builds and validates the entity here — not in the HTTP handler —
// so every caller of this service gets the same validation, including a
// future worker or gRPC handler that never goes through delivery/http.
func (s *service) Create(ctx context.Context, name string, price int64) (entity.Product, error) {
	product, err := entity.NewProduct(name, price)
	if err != nil {
		return entity.Product{}, apperrors.NewInvalidInput("data produk tidak valid", err)
	}
	if err := s.repo.Create(ctx, product); err != nil {
		return entity.Product{}, apperrors.Wrap(codes.INTERNAL, "gagal membuat produk", err)
	}
	return product, nil
}

func (s *service) GetByID(ctx context.Context, id string) (entity.Product, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return entity.Product{}, apperrors.Wrap(codes.INTERNAL, "gagal mengambil produk", err)
	}
	return product, nil
}

func (s *service) List(ctx context.Context, filter entity.ListFilter) ([]entity.Product, error) {
	products, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, apperrors.Wrap(codes.INTERNAL, "gagal mengambil daftar produk", err)
	}
	return products, nil
}

func (s *service) Update(ctx context.Context, id string, name string, price int64) (entity.Product, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return entity.Product{}, apperrors.Wrap(codes.INTERNAL, "gagal mengambil produk", err)
	}
	if err := product.Rename(name); err != nil {
		return entity.Product{}, apperrors.NewInvalidInput("nama produk tidak valid", err)
	}
	if err := product.Reprice(price); err != nil {
		return entity.Product{}, apperrors.NewInvalidInput("harga produk tidak valid", err)
	}
	if err := s.repo.Update(ctx, product); err != nil {
		return entity.Product{}, apperrors.Wrap(codes.INTERNAL, "gagal mengubah produk", err)
	}
	return product, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperrors.Wrap(codes.INTERNAL, "gagal menghapus produk", err)
	}
	return nil
}
