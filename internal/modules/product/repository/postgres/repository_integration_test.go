//go:build integration

// This file only runs with `go test -tags=integration ./...` (needs Docker).
// Plain `go test ./...` (and CI without Docker) skips it entirely, so the
// unit test suite stays fast and hermetic. It exists to cover the actual
// gorm query logic (ILIKE, soft-delete filtering, RowsAffected checks) that
// service/service_test.go's fake repository can't exercise.
package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"template-cleanarch-go-v1/internal/modules/product/entity"
	productpg "template-cleanarch-go-v1/internal/modules/product/repository/postgres"
	apperrors "template-cleanarch-go-v1/internal/pkg/errors"
	"template-cleanarch-go-v1/internal/pkg/errors/codes"
)

const createProductsTable = `
CREATE TABLE products (
	id         TEXT PRIMARY KEY,
	name       TEXT NOT NULL,
	price      BIGINT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL,
	updated_at TIMESTAMPTZ NOT NULL,
	deleted_at TIMESTAMPTZ
)`

func newTestRepository(t *testing.T) *productpg.Repository {
	t.Helper()
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("product_test"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(createProductsTable).Error)

	return productpg.New(db)
}

func TestRepository_CreateAndGetByID(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	product, err := entity.NewProduct("Kabel Fiber Optik", 150_000)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, product))

	got, err := repo.GetByID(ctx, product.ID)
	require.NoError(t, err)
	assert.Equal(t, product.Name, got.Name)
	assert.Equal(t, product.Price, got.Price)
}

func TestRepository_GetByID_NotFound(t *testing.T) {
	repo := newTestRepository(t)

	_, err := repo.GetByID(context.Background(), "PRD-does-not-exist")

	require.Error(t, err)
	assert.Equal(t, codes.NOT_FOUND, apperrors.FromError(err).Code)
}

func TestRepository_List_FiltersByNameCaseInsensitive(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	fiber, err := entity.NewProduct("Kabel Fiber Optik", 150_000)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, fiber))
	utp, err := entity.NewProduct("Kabel UTP Cat6", 80_000)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, utp))

	results, err := repo.List(ctx, entity.ListFilter{Name: "fiber"})

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, fiber.ID, results[0].ID)
}

func TestRepository_Update_NotFound(t *testing.T) {
	repo := newTestRepository(t)

	ghost := entity.Product{ID: "PRD-does-not-exist", Name: "x", Price: 1, UpdatedAt: time.Now()}
	err := repo.Update(context.Background(), ghost)

	require.Error(t, err)
	assert.Equal(t, codes.NOT_FOUND, apperrors.FromError(err).Code)
}

func TestRepository_Delete_IsSoftAndExcludedFromListAndGet(t *testing.T) {
	repo := newTestRepository(t)
	ctx := context.Background()

	product, err := entity.NewProduct("Kabel Fiber Optik", 150_000)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, product))

	require.NoError(t, repo.Delete(ctx, product.ID))

	_, err = repo.GetByID(ctx, product.ID)
	assert.Equal(t, codes.NOT_FOUND, apperrors.FromError(err).Code)

	results, err := repo.List(ctx, entity.ListFilter{})
	require.NoError(t, err)
	assert.Empty(t, results)

	// Deleting again must not silently succeed against an already-deleted row.
	err = repo.Delete(ctx, product.ID)
	assert.Equal(t, codes.NOT_FOUND, apperrors.FromError(err).Code)
}
