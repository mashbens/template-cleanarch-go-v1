// Package http is the delivery layer: bind, delegate to service, respond.
// It must not construct or validate entity.Order itself — that
// responsibility belongs to the service/entity layers.
package http

import (
	"github.com/gin-gonic/gin"

	"template-cleanarch-go-v1/internal/modules/order/service"
	apperrors "template-cleanarch-go-v1/internal/pkg/errors"
	"template-cleanarch-go-v1/internal/pkg/response"
)

type Handler struct {
	service service.Service
}

func newHandler(service service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) create(ctx *gin.Context) {
	var req createOrderRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.New(ctx, nil, apperrors.NewInvalidInput("payload tidak valid", err))
		return
	}
	order, err := h.service.Create(ctx.Request.Context(), req.ProductID, req.Quantity)
	response.New(ctx, newOrderResponse(order), err)
}

func (h *Handler) getByID(ctx *gin.Context) {
	order, err := h.service.GetByID(ctx.Request.Context(), ctx.Param("id"))
	response.New(ctx, newOrderResponse(order), err)
}

func (h *Handler) list(ctx *gin.Context) {
	orders, err := h.service.List(ctx.Request.Context())
	response.New(ctx, newOrderListResponse(orders), err)
}

func (h *Handler) delete(ctx *gin.Context) {
	err := h.service.Delete(ctx.Request.Context(), ctx.Param("id"))
	response.New(ctx, nil, err)
}
