package http

import "template-cleanarch-go-v1/internal/modules/product/entity"

// Request/response shapes live here, not in entity — entity must stay free
// of json tags. Handlers only bind presence/shape (binding:"required"); the
// actual business rules (name length, price > 0) are enforced once, in
// entity + service, so this DTO layer never duplicates that logic.
type createProductRequest struct {
	Name  string `json:"name" binding:"required"`
	Price int64  `json:"price" binding:"required"`
}

type updateProductRequest struct {
	Name  string `json:"name" binding:"required"`
	Price int64  `json:"price" binding:"required"`
}

type listProductQuery struct {
	Name string `form:"name" binding:"omitempty"`
}

type productResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Price     int64  `json:"price"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func newProductResponse(p entity.Product) productResponse {
	return productResponse{
		ID:        p.ID,
		Name:      string(p.Name),
		Price:     int64(p.Price),
		CreatedAt: p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func newProductListResponse(products []entity.Product) []productResponse {
	result := make([]productResponse, len(products))
	for i, p := range products {
		result[i] = newProductResponse(p)
	}
	return result
}
