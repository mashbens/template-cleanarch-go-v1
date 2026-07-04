package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	orderEntity "template-cleanarch-go-v1/internal/modules/order/entity"
	"template-cleanarch-go-v1/internal/modules/order/service"
	productEntity "template-cleanarch-go-v1/internal/modules/product/entity"
	apperrors "template-cleanarch-go-v1/internal/pkg/errors"
	"template-cleanarch-go-v1/internal/pkg/errors/codes"
)

// fakeRepository is a hand-written stand-in for service.Repository — same
// no-DB, no-mockgen convention as product/service/service_test.go.
type fakeRepository struct {
	orders map[string]orderEntity.Order
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{orders: map[string]orderEntity.Order{}}
}

func (f *fakeRepository) Create(_ context.Context, order orderEntity.Order) error {
	f.orders[order.ID] = order
	return nil
}

func (f *fakeRepository) GetByID(_ context.Context, id string) (orderEntity.Order, error) {
	order, ok := f.orders[id]
	if !ok {
		return orderEntity.Order{}, apperrors.NewNotFound("pesanan tidak ditemukan", nil)
	}
	return order, nil
}

func (f *fakeRepository) List(_ context.Context) ([]orderEntity.Order, error) {
	result := make([]orderEntity.Order, 0, len(f.orders))
	for _, o := range f.orders {
		result = append(result, o)
	}
	return result, nil
}

func (f *fakeRepository) Delete(_ context.Context, id string) error {
	delete(f.orders, id)
	return nil
}

// fakeProductService is a hand-written stand-in for product/service.Service.
// order/service depends only on that Service *interface* (never on
// product/repository/postgres), so this test can fake it without a database.
type fakeProductService struct {
	products map[string]productEntity.Product
}

func newFakeProductService(products ...productEntity.Product) *fakeProductService {
	m := make(map[string]productEntity.Product, len(products))
	for _, p := range products {
		m[p.ID] = p
	}
	return &fakeProductService{products: m}
}

func (f *fakeProductService) Create(_ context.Context, _ string, _ int64) (productEntity.Product, error) {
	panic("not used by order/service")
}

func (f *fakeProductService) GetByID(_ context.Context, id string) (productEntity.Product, error) {
	product, ok := f.products[id]
	if !ok {
		return productEntity.Product{}, apperrors.NewNotFound("produk tidak ditemukan", nil)
	}
	return product, nil
}

func (f *fakeProductService) List(_ context.Context, _ productEntity.ListFilter) ([]productEntity.Product, error) {
	panic("not used by order/service")
}

func (f *fakeProductService) Update(_ context.Context, _ string, _ string, _ int64) (productEntity.Product, error) {
	panic("not used by order/service")
}

func (f *fakeProductService) Delete(_ context.Context, _ string) error {
	panic("not used by order/service")
}

func TestService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("valid order snapshots product name/price and persists", func(t *testing.T) {
		product, err := productEntity.NewProduct("Kabel Fiber Optik", 150_000)
		require.NoError(t, err)
		repo := newFakeRepository()
		svc := service.New(repo, newFakeProductService(product))

		order, err := svc.Create(ctx, product.ID, 3)

		require.NoError(t, err)
		assert.Equal(t, product.ID, order.ProductID)
		assert.Equal(t, "Kabel Fiber Optik", order.ProductName)
		assert.Equal(t, int64(150_000), order.UnitPrice)
		assert.Equal(t, int64(450_000), order.TotalPrice)
		_, stored := repo.orders[order.ID]
		assert.True(t, stored)
	})

	t.Run("unknown product surfaces a NOT_FOUND app error and never persists", func(t *testing.T) {
		repo := newFakeRepository()
		svc := service.New(repo, newFakeProductService())

		_, err := svc.Create(ctx, "PRD-does-not-exist", 1)

		require.Error(t, err)
		assert.Equal(t, codes.NOT_FOUND, apperrors.FromError(err).Code)
		assert.Empty(t, repo.orders)
	})

	t.Run("non-positive quantity is rejected before hitting the repository", func(t *testing.T) {
		product, err := productEntity.NewProduct("Kabel Fiber Optik", 150_000)
		require.NoError(t, err)
		repo := newFakeRepository()
		svc := service.New(repo, newFakeProductService(product))

		_, err = svc.Create(ctx, product.ID, 0)

		require.Error(t, err)
		assert.Equal(t, codes.INVALID_INPUT, apperrors.FromError(err).Code)
		assert.Empty(t, repo.orders)
	})
}

func TestService_Delete(t *testing.T) {
	ctx := context.Background()
	product, err := productEntity.NewProduct("Kabel Fiber Optik", 150_000)
	require.NoError(t, err)
	repo := newFakeRepository()
	svc := service.New(repo, newFakeProductService(product))

	created, err := svc.Create(ctx, product.ID, 1)
	require.NoError(t, err)

	require.NoError(t, svc.Delete(ctx, created.ID))

	_, getErr := svc.GetByID(ctx, created.ID)
	assert.Equal(t, codes.NOT_FOUND, apperrors.FromError(getErr).Code)
}
