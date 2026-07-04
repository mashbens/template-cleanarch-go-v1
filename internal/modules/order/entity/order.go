// Package entity holds the Order domain model and its invariants. Like
// product/entity, it has zero framework dependencies and is the only place
// allowed to decide what a "valid" order looks like.
package entity

import (
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
)

const idPrefix = "ORD"

type Quantity int

func NewQuantity(raw int) (Quantity, error) {
	if raw <= 0 {
		return 0, fmt.Errorf("quantity must be greater than zero")
	}
	return Quantity(raw), nil
}

// Order snapshots the product name/price at the time of purchase, so a
// later rename/reprice of the product never changes a past order's totals.
type Order struct {
	ID          string
	ProductID   string
	ProductName string
	UnitPrice   int64
	Quantity    Quantity
	TotalPrice  int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

func NewOrder(productID, productName string, unitPrice int64, quantity int) (Order, error) {
	qty, err := NewQuantity(quantity)
	if err != nil {
		return Order{}, err
	}
	now := time.Now()
	return Order{
		ID:          fmt.Sprintf("%s-%s", idPrefix, ulid.Make().String()),
		ProductID:   productID,
		ProductName: productName,
		UnitPrice:   unitPrice,
		Quantity:    qty,
		TotalPrice:  unitPrice * int64(qty),
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}
