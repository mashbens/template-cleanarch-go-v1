// Package http is the delivery layer: bind, delegate to service, respond.
// It must not construct or validate entity.Product itself — that
// responsibility belongs to the service/entity layers so a future worker
// or gRPC handler gets the same guarantees without re-implementing them.
package http

import (
	"github.com/gin-gonic/gin"

	"template-cleanarch-go-v1/internal/modules/product/entity"
	"template-cleanarch-go-v1/internal/modules/product/service"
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
	var req createProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.New(ctx, nil, apperrors.NewInvalidInput("payload tidak valid", err))
		return
	}
	product, err := h.service.Create(ctx.Request.Context(), req.Name, req.Price)
	response.New(ctx, newProductResponse(product), err)
}

func (h *Handler) getByID(ctx *gin.Context) {
	product, err := h.service.GetByID(ctx.Request.Context(), ctx.Param("id"))
	response.New(ctx, newProductResponse(product), err)
}

func (h *Handler) list(ctx *gin.Context) {
	var query listProductQuery
	if err := ctx.ShouldBindQuery(&query); err != nil {
		response.New(ctx, nil, apperrors.NewInvalidInput("query tidak valid", err))
		return
	}
	products, err := h.service.List(ctx.Request.Context(), entity.ListFilter{Name: query.Name})
	response.New(ctx, newProductListResponse(products), err)
}

func (h *Handler) update(ctx *gin.Context) {
	var req updateProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.New(ctx, nil, apperrors.NewInvalidInput("payload tidak valid", err))
		return
	}
	product, err := h.service.Update(ctx.Request.Context(), ctx.Param("id"), req.Name, req.Price)
	response.New(ctx, newProductResponse(product), err)
}

func (h *Handler) delete(ctx *gin.Context) {
	err := h.service.Delete(ctx.Request.Context(), ctx.Param("id"))
	response.New(ctx, nil, err)
}
