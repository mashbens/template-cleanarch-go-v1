package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"template-cleanarch-go-v1/internal/modules/product/entity"
	"template-cleanarch-go-v1/internal/modules/product/service"
	apperrors "template-cleanarch-go-v1/internal/pkg/errors"
	"template-cleanarch-go-v1/internal/pkg/errors/codes"
)

// fakeRepository is a hand-written stand-in for service.Repository. Because
// service only depends on the Repository interface it declares — not on the
// postgres package — this test needs no database, no mockgen, no docker.
type fakeRepository struct {
	products map[string]entity.Product
	err      error
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{products: map[string]entity.Product{}}
}

func (f *fakeRepository) Create(_ context.Context, product entity.Product) error {
	if f.err != nil {
		return f.err
	}
	f.products[product.ID] = product
	return nil
}

func (f *fakeRepository) GetByID(_ context.Context, id string) (entity.Product, error) {
	if f.err != nil {
		return entity.Product{}, f.err
	}
	product, ok := f.products[id]
	if !ok {
		return entity.Product{}, apperrors.NewNotFound("produk tidak ditemukan", nil)
	}
	return product, nil
}

func (f *fakeRepository) List(_ context.Context, _ entity.ListFilter) ([]entity.Product, error) {
	if f.err != nil {
		return nil, f.err
	}
	result := make([]entity.Product, 0, len(f.products))
	for _, p := range f.products {
		result = append(result, p)
	}
	return result, nil
}

func (f *fakeRepository) Update(_ context.Context, product entity.Product) error {
	if f.err != nil {
		return f.err
	}
	f.products[product.ID] = product
	return nil
}

func (f *fakeRepository) Delete(_ context.Context, id string) error {
	if f.err != nil {
		return f.err
	}
	delete(f.products, id)
	return nil
}

func TestService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("valid input persists a product", func(t *testing.T) {
		repo := newFakeRepository()
		svc := service.New(repo)

		product, err := svc.Create(ctx, "Kabel Fiber Optik", 150_000)

		require.NoError(t, err)
		assert.Equal(t, entity.ProductName("Kabel Fiber Optik"), product.Name)
		assert.Contains(t, product.ID, "PRD-")
		_, stored := repo.products[product.ID]
		assert.True(t, stored)
	})

	t.Run("blank name is rejected before hitting the repository", func(t *testing.T) {
		repo := newFakeRepository()
		svc := service.New(repo)

		_, err := svc.Create(ctx, "   ", 150_000)

		require.Error(t, err)
		appErr := apperrors.FromError(err)
		assert.Equal(t, codes.INVALID_INPUT, appErr.Code)
		assert.Empty(t, repo.products, "invalid input must never reach the repository")
	})

	t.Run("non-positive price is rejected", func(t *testing.T) {
		repo := newFakeRepository()
		svc := service.New(repo)

		_, err := svc.Create(ctx, "Kabel Fiber Optik", 0)

		require.Error(t, err)
		assert.Equal(t, codes.INVALID_INPUT, apperrors.FromError(err).Code)
	})
}

func TestService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("updates name and price of an existing product", func(t *testing.T) {
		repo := newFakeRepository()
		svc := service.New(repo)
		created, err := svc.Create(ctx, "Kabel Fiber Optik", 150_000)
		require.NoError(t, err)

		updated, err := svc.Update(ctx, created.ID, "Kabel Fiber Optik Premium", 200_000)

		require.NoError(t, err)
		assert.Equal(t, entity.ProductName("Kabel Fiber Optik Premium"), updated.Name)
		assert.Equal(t, entity.Price(200_000), updated.Price)
	})

	t.Run("unknown id surfaces a NOT_FOUND app error", func(t *testing.T) {
		repo := newFakeRepository()
		svc := service.New(repo)

		_, err := svc.Update(ctx, "PRD-does-not-exist", "New Name", 10_000)

		require.Error(t, err)
		assert.Equal(t, codes.NOT_FOUND, apperrors.FromError(err).Code)
	})
}

func TestService_Delete(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepository()
	svc := service.New(repo)
	created, err := svc.Create(ctx, "Kabel Fiber Optik", 150_000)
	require.NoError(t, err)

	require.NoError(t, svc.Delete(ctx, created.ID))

	_, getErr := svc.GetByID(ctx, created.ID)
	assert.Equal(t, codes.NOT_FOUND, apperrors.FromError(getErr).Code)
}
