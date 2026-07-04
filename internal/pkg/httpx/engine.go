package httpx

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"template-cleanarch-go-v1/internal/pkg/errors"
	"template-cleanarch-go-v1/internal/pkg/errors/codes"
	"template-cleanarch-go-v1/internal/pkg/response"
)

// NewEngine builds the gin.Engine shared by every module. Modules only ever
// receive a *gin.RouterGroup from the composition root — they never build
// their own engine, so cross-cutting concerns (mode, trusted proxies,
// 404/405 shape) stay in one place.
func NewEngine(env string) *gin.Engine {
	if strings.EqualFold(env, "production") {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery())

	if err := engine.SetTrustedProxies(nil); err != nil {
		panic(fmt.Sprintf("httpx: failed to set trusted proxies: %v", err))
	}

	engine.NoRoute(func(ctx *gin.Context) {
		response.New(ctx, nil, errors.New(codes.NOT_FOUND, "route not found", fmt.Errorf("no matching route")))
	})
	engine.NoMethod(func(ctx *gin.Context) {
		response.New(ctx, nil, errors.New(codes.INVALID_INPUT, "method not allowed", fmt.Errorf("method not allowed")))
	})

	return engine
}
