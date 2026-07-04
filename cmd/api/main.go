package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"template-cleanarch-go-v1/cmd/api/internal/config"
)

func main() {
	_ = godotenv.Load() // dev convenience only; real deploys set env vars directly

	ctx := context.Background()
	app, err := config.New(ctx)
	if err != nil {
		fmt.Println("[FATAL] failed to initialize app:", err.Error())
		os.Exit(1)
	}

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- app.Run()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	failed := false
	select {
	case err := <-serverErr:
		if err != nil {
			fmt.Println("[FATAL] server stopped unexpectedly:", err.Error())
			failed = true
		}
	case <-quit:
	}

	// Always run shutdown, whether we got here from a signal or a server
	// failure, so logs get flushed and the DB connection is closed either way.
	app.Shutdown(ctx)

	if failed {
		os.Exit(1)
	}
}
