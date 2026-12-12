package main

import (
	"context"
	"transaction/internal/app"
	"transaction/internal/config"
	"transaction/internal/logger"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load()

	if err != nil {
		panic(err)
	}

	logger := logger.New(cfg)

	application := app.New(&logger, cfg)

	if err := application.Run(ctx); err != nil {
		logger.Fatal().Err(err).Msg("error")
	}
}
