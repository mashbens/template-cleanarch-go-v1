// Package postgres is an adapter: it implements service.Repository using
// gorm. It depends inward on entity + service (to assert conformance to the
// port), never the other way around — service does not import this package.
package postgres

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"template-cleanarch-go-v1/internal/modules/order/entity"
	"template-cleanarch-go-v1/internal/modules/order/service"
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

func (r *Repository) Create(ctx context.Context, order entity.Order) error {
	return r.db.WithContext(ctx).Create(ptr(fromEntity(order))).Error
}

func (r *Repository) GetByID(ctx context.Context, id string) (entity.Order, error) {
	var row model
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&row).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return entity.Order{}, apperrors.NewNotFound("pesanan tidak ditemukan", err)
	case err != nil:
		return entity.Order{}, err
	}
	return row.toEntity(), nil
}

func (r *Repository) List(ctx context.Context) ([]entity.Order, error) {
	var rows []model
	if err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("created_at DESC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	orders := make([]entity.Order, len(rows))
	for i, row := range rows {
		orders[i] = row.toEntity()
	}
	return orders, nil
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
		return apperrors.NewNotFound("pesanan tidak ditemukan", gorm.ErrRecordNotFound)
	}
	return nil
}

func ptr[T any](v T) *T { return &v }
