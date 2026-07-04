package http

import (
	"github.com/gin-gonic/gin"

	"template-cleanarch-go-v1/internal/modules/order/service"
)

// RegisterRoutes wires this module's handlers onto a router group owned by
// the composition root. The module never creates its own *gin.Engine.
func RegisterRoutes(router *gin.RouterGroup, svc service.Service) {
	h := newHandler(svc)

	orders := router.Group("/orders/v1")
	orders.POST("", h.create)
	orders.GET("", h.list)
	orders.GET("/:id", h.getByID)
	orders.DELETE("/:id", h.delete)
}
