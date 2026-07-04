package http

import "template-cleanarch-go-v1/internal/modules/order/entity"

// Request/response shapes live here, not in entity — entity must stay free
// of json tags. Handlers only bind presence/shape (binding:"required"); the
// actual business rule (quantity > 0) is enforced once, in entity + service.
type createOrderRequest struct {
	ProductID string `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required"`
}

type orderResponse struct {
	ID          string `json:"id"`
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	UnitPrice   int64  `json:"unit_price"`
	Quantity    int    `json:"quantity"`
	TotalPrice  int64  `json:"total_price"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func newOrderResponse(o entity.Order) orderResponse {
	return orderResponse{
		ID:          o.ID,
		ProductID:   o.ProductID,
		ProductName: o.ProductName,
		UnitPrice:   o.UnitPrice,
		Quantity:    int(o.Quantity),
		TotalPrice:  o.TotalPrice,
		CreatedAt:   o.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func newOrderListResponse(orders []entity.Order) []orderResponse {
	result := make([]orderResponse, len(orders))
	for i, o := range orders {
		result[i] = newOrderResponse(o)
	}
	return result
}
