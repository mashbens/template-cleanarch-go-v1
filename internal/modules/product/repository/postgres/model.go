package postgres

import (
	"time"

	"template-cleanarch-go-v1/internal/modules/product/entity"
)

// model is the gorm-mapped row shape. It stays private to this package —
// nothing outside `postgres` should ever see a gorm tag.
type model struct {
	ID        string `gorm:"primaryKey"`
	Name      string
	Price     int64
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func (model) TableName() string { return "products" }

func fromEntity(p entity.Product) model {
	return model{
		ID:        p.ID,
		Name:      string(p.Name),
		Price:     int64(p.Price),
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		DeletedAt: p.DeletedAt,
	}
}

func (m model) toEntity() entity.Product {
	return entity.Product{
		ID:        m.ID,
		Name:      entity.ProductName(m.Name),
		Price:     entity.Price(m.Price),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: m.DeletedAt,
	}
}
