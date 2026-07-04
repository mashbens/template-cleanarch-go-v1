// Package postgres is an adapter: it implements service.Repository using
// gorm. It depends inward on entity + service (to assert conformance to the
// port), never the other way around — service does not import this package.
package postgres

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"template-cleanarch-go-v1/internal/modules/product/entity"
	"template-cleanarch-go-v1/internal/modules/product/service"
	apperrors "template-cleanarch-go-v1/internal/pkg/errors"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Compile-time proof that this adapter satisfies the port the use case
// declared. If someone changes service.Repository without updating this
// file, the build breaks here — not at a call site three layers away.
var _ service.Repository = (*Repository)(nil)

func (r *Repository) Create(ctx context.Context, product entity.Product) error {
	return r.db.WithContext(ctx).Create(ptr(fromEntity(product))).Error
}

func (r *Repository) GetByID(ctx context.Context, id string) (entity.Product, error) {
	var row model
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&row).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return entity.Product{}, apperrors.NewNotFound("produk tidak ditemukan", err)
	case err != nil:
		return entity.Product{}, err
	}
	return row.toEntity(), nil
}

func (r *Repository) List(ctx context.Context, filter entity.ListFilter) ([]entity.Product, error) {
	query := r.db.WithContext(ctx).Where("deleted_at IS NULL")
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}
	var rows []model
	if err := query.Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	products := make([]entity.Product, len(rows))
	for i, row := range rows {
		products[i] = row.toEntity()
	}
	return products, nil
}

func (r *Repository) Update(ctx context.Context, product entity.Product) error {
	result := r.db.WithContext(ctx).
		Model(&model{}).
		Where("id = ? AND deleted_at IS NULL", product.ID).
		Updates(map[string]any{
			"name":       string(product.Name),
			"price":      int64(product.Price),
			"updated_at": product.UpdatedAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFound("produk tidak ditemukan", gorm.ErrRecordNotFound)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).
		Model(&model{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", gorm.Expr("NOW()"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFound("produk tidak ditemukan", gorm.ErrRecordNotFound)
	}
	return nil
}

func ptr[T any](v T) *T { return &v }
