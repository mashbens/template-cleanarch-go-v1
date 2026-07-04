// Package config is the composition root: the only place in the whole
// codebase where infrastructure (db) and modules (product) are constructed
// and connected together.
package config

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"template-cleanarch-go-v1/cmd/api/internal/env"
	"template-cleanarch-go-v1/internal/modules/order"
	"template-cleanarch-go-v1/internal/modules/product"
	"template-cleanarch-go-v1/internal/pkg/database"
	"template-cleanarch-go-v1/internal/pkg/httpx"
	"template-cleanarch-go-v1/internal/pkg/logger"
)

type App struct {
	httpServer *http.Server
	db         *gorm.DB
	log        *zap.Logger
}

func New(ctx context.Context) (*App, error) {
	appEnv, err := env.Load()
	if err != nil {
		return nil, fmt.Errorf("load env: %w", err)
	}

	log, err := logger.New(appEnv.Env)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}

	db, err := database.NewPostgres(appEnv.DatabaseDSN, database.PoolConfig{
		MaxOpenConn:     appEnv.DBMaxOpenConn,
		MaxIdleConn:     appEnv.DBMaxIdleConn,
		ConnMaxLifetime: appEnv.DBConnMaxLifetime,
		ConnMaxIdleTime: appEnv.DBConnMaxIdleTime,
	})
	if err != nil {
		return nil, fmt.Errorf("init database: %w", err)
	}

	engine := httpx.NewEngine(appEnv.Env)
	apiRoute := engine.Group("/api")

	// Register modules here. Each module only receives what it needs
	// (a router group + its own db handle) — never the whole App.
	// order depends on product's Service port (not its repository) to look
	// up product data — the cross-module read pattern described in the README.
	productSvc := product.NewModule(apiRoute, db)
	order.NewModule(apiRoute, db, productSvc)

	return &App{
		httpServer: &http.Server{Addr: ":" + appEnv.Port, Handler: engine},
		db:         db,
		log:        log,
	}, nil
}

func (a *App) Run() error {
	a.log.Info("starting http server", zap.String("addr", a.httpServer.Addr))
	if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (a *App) Shutdown(ctx context.Context) {
	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		a.log.Error("failed to shutdown http server", zap.Error(err))
	}
	if err := database.Disconnect(a.db); err != nil {
		a.log.Error("failed to disconnect database", zap.Error(err))
	}
	_ = a.log.Sync()
}
