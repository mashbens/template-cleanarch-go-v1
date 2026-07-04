package http

import (
	"github.com/gin-gonic/gin"

	"template-cleanarch-go-v1/internal/modules/product/service"
)

// RegisterRoutes wires this module's handlers onto a router group owned by
// the composition root. The module never creates its own *gin.Engine.
func RegisterRoutes(router *gin.RouterGroup, svc service.Service) {
	h := newHandler(svc)

	products := router.Group("/products/v1")
	products.POST("", h.create)
	products.GET("", h.list)
	products.GET("/:id", h.getByID)
	products.PUT("/:id", h.update)
	products.DELETE("/:id", h.delete)
}
