package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"referral-rewards-system/internal/app"
	"referral-rewards-system/internal/config"
	"referral-rewards-system/pkg/closer"
	"referral-rewards-system/pkg/logger"
)

func main() {
	if err := logger.InitDefault(); err != nil {
		panic(fmt.Errorf("failed to initialize logger: %w", err))
	}

	appCtx, appCancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer appCancel()
	defer gracefulShutdown()

	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load configuration", zap.Error(err))
		return
	}

	closer.Configure(syscall.SIGINT, syscall.SIGTERM)

	a, err := app.New(appCtx, cfg)
	if err != nil {
		logger.Error("Failed to initialize application", zap.Error(err))
		return
	}

	if err = a.Start(appCtx); err != nil {
		logger.Error("Failed to start application", zap.Error(err))
		return
	}
}

func gracefulShutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := closer.CloseAll(ctx); err != nil {
		logger.Error("Error during shutdown", zap.Error(err))
	}
}
