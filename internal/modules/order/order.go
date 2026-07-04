// Package order is the module's composition root: it is the only file
// outside cmd/ that is allowed to import both repository/postgres and
// service and delivery/http together, wiring the concrete adapter into the
// use case and registering routes.
//
// NewModule takes product/service.Service as a constructor argument — the
// concrete demonstration of the README's cross-module rule: a module that
// needs another module's data depends on that module's Service port, never
// on its repository or its postgres adapter.
package order

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"template-cleanarch-go-v1/internal/modules/order/delivery/http"
	"template-cleanarch-go-v1/internal/modules/order/repository/postgres"
	"template-cleanarch-go-v1/internal/modules/order/service"
	productsvc "template-cleanarch-go-v1/internal/modules/product/service"
)

// NewModule wires repository -> service -> delivery and registers routes.
// products is product's Service port, passed in by the composition root
// (cmd/api/internal/config) — order never constructs it itself.
func NewModule(router *gin.RouterGroup, db *gorm.DB, products productsvc.Service) service.Service {
	repo := postgres.New(db)
	svc := service.New(repo, products)
	http.RegisterRoutes(router, svc)
	return svc
}
