// Package product is the module's composition root: it is the only file
// outside cmd/ that is allowed to import both repository/postgres and
// service and delivery/http together, wiring the concrete adapter into the
// use case and registering routes.
//
// If another module ever needs product data, it must depend on
// product/service.Service (constructed here and passed in), never reach
// into repository/postgres or redeclare its own client to the products
// table.
package product

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"template-cleanarch-go-v1/internal/modules/product/delivery/http"
	"template-cleanarch-go-v1/internal/modules/product/repository/postgres"
	"template-cleanarch-go-v1/internal/modules/product/service"
)

// NewModule wires repository -> service -> delivery and registers routes.
// It returns the Service port (not the repository) so that, if another
// module needs to depend on this one, it is only ever given the use-case
// interface — see the package doc above.
func NewModule(router *gin.RouterGroup, db *gorm.DB) service.Service {
	repo := postgres.New(db)
	svc := service.New(repo)
	http.RegisterRoutes(router, svc)
	return svc
}
