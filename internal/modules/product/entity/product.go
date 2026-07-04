// Package entity holds the Product domain model and its invariants.
// It has zero framework dependencies (no gin, no gorm, no json tags) and is
// the only place allowed to decide what a "valid" product looks like —
// service and delivery both call into here rather than re-implementing
// validation of their own.
package entity

import (
	"fmt"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

const idPrefix = "PRD"

type ProductName string

func NewProductName(raw string) (ProductName, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("product name must not be blank")
	}
	if len(trimmed) > 200 {
		return "", fmt.Errorf("product name must be at most 200 characters")
	}
	return ProductName(trimmed), nil
}

type Price int64

func NewPrice(value int64) (Price, error) {
	if value <= 0 {
		return 0, fmt.Errorf("price must be greater than zero")
	}
	return Price(value), nil
}

type Product struct {
	ID        string
	Name      ProductName
	Price     Price
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// NewProduct constructs a Product, generating its ID and validating every
// field through the value-object constructors above. Any caller — an HTTP
// handler, a worker, another module — gets the same guarantees for free.
func NewProduct(name string, price int64) (Product, error) {
	productName, err := NewProductName(name)
	if err != nil {
		return Product{}, err
	}
	productPrice, err := NewPrice(price)
	if err != nil {
		return Product{}, err
	}
	now := time.Now()
	return Product{
		ID:        fmt.Sprintf("%s-%s", idPrefix, ulid.Make().String()),
		Name:      productName,
		Price:     productPrice,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Rename/Reprice mutate the product in place after re-validating the new
// value, so an update can never leave the entity in an invalid state.
func (p *Product) Rename(name string) error {
	productName, err := NewProductName(name)
	if err != nil {
		return err
	}
	p.Name = productName
	p.UpdatedAt = time.Now()
	return nil
}

func (p *Product) Reprice(price int64) error {
	productPrice, err := NewPrice(price)
	if err != nil {
		return err
	}
	p.Price = productPrice
	p.UpdatedAt = time.Now()
	return nil
}

type ListFilter struct {
	Name string
}
