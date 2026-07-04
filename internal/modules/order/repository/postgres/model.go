package postgres

import (
	"time"

	"template-cleanarch-go-v1/internal/modules/order/entity"
)

// model is the gorm-mapped row shape. It stays private to this package —
// nothing outside `postgres` should ever see a gorm tag.
type model struct {
	ID          string `gorm:"primaryKey"`
	ProductID   string
	ProductName string
	UnitPrice   int64
	Quantity    int
	TotalPrice  int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

func (model) TableName() string { return "orders" }

func fromEntity(o entity.Order) model {
	return model{
		ID:          o.ID,
		ProductID:   o.ProductID,
		ProductName: o.ProductName,
		UnitPrice:   o.UnitPrice,
		Quantity:    int(o.Quantity),
		TotalPrice:  o.TotalPrice,
		CreatedAt:   o.CreatedAt,
		UpdatedAt:   o.UpdatedAt,
		DeletedAt:   o.DeletedAt,
	}
}

func (m model) toEntity() entity.Order {
	return entity.Order{
		ID:          m.ID,
		ProductID:   m.ProductID,
		ProductName: m.ProductName,
		UnitPrice:   m.UnitPrice,
		Quantity:    entity.Quantity(m.Quantity),
		TotalPrice:  m.TotalPrice,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   m.DeletedAt,
	}
}
