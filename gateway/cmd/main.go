package main

import (
	"context"
	"gateway/internal/app"
	"gateway/internal/config"
	"gateway/internal/logger"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load()

	if err != nil {
		panic(err)
	}

	createdLogger := logger.New(cfg)
	application := app.New(&createdLogger, cfg)

	if err := application.Run(ctx); err != nil {
		createdLogger.Fatal().Err(err).Msg("error happen")
	}
}