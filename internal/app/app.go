package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"referral-rewards-system/internal/api/health"
	"referral-rewards-system/internal/config"
	"referral-rewards-system/pkg/closer"
	"referral-rewards-system/pkg/logger"
	"referral-rewards-system/pkg/middleware"
)

type App struct {
	cfg         *config.Config
	diContainer *diContainer
	httpServer  *http.Server
	router      *gin.Engine
}

func New(ctx context.Context, cfg *config.Config) (*App, error) {
	app := &App{cfg: cfg}

	if err := app.initDeps(ctx); err != nil {
		return nil, err
	}

	return app, nil
}

func (app *App) Start(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		if err := app.runHTTPServer(ctx); err != nil {
			errCh <- fmt.Errorf("http server crashed: %v", err)
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("Shutdown signal received")
	case err := <-errCh:
		logger.Error("Component crashed, shutting down", zap.Error(err))
		return err
	}

	return nil
}

func (app *App) initDeps(ctx context.Context) error {
	inits := []func(context.Context) error{
		app.initDI,
		app.initMigrations,
		app.initCloser,
		app.initRouter,
		app.initHTTPServer,
	}

	for _, f := range inits {
		if err := f(ctx); err != nil {
			return err
		}
	}

	logger.Info("All dependencies initialized successfully")
	return nil
}

func (app *App) initDI(_ context.Context) error {
	app.diContainer = NewDiContainer(app.cfg)
	return nil
}

func (app *App) initMigrations(ctx context.Context) error {
	if err := app.diContainer.RunMigrations(ctx); err != nil {
		logger.Error("Failed to run migrations", zap.Error(err))
		return err
	}
	return nil
}

func (app *App) initCloser(_ context.Context) error {
	return nil
}

func (app *App) initRouter(ctx context.Context) error {
	app.router = gin.Default()

	app.router.Use(logger.HTTPMiddleware)
	app.router.Use(middleware.CORSMiddleware())
	app.router.GET("/health", health.Handler)

	authAPI, err := app.diContainer.AuthV1API(ctx)
	if err != nil {
		return fmt.Errorf("failed to create auth API: %w", err)
	}

	userAPI, err := app.diContainer.UserV1API(ctx)
	if err != nil {
		return fmt.Errorf("failed to create user API: %w", err)
	}

	taskAPI, err := app.diContainer.TaskV1API(ctx)
	if err != nil {
		return fmt.Errorf("failed to create task API: %w", err)
	}

	authMiddleware := middleware.AuthMiddleware(app.cfg)

	authGroup := app.router.Group("/auth")
	{
		authGroup.POST("/register", authAPI.Register)
		authGroup.POST("/login", authAPI.Login)
	}

	usersGroup := app.router.Group("/users")
	usersGroup.Use(authMiddleware)
	{
		usersGroup.GET("/me", userAPI.GetMe)
		usersGroup.POST("/referrer", taskAPI.SetReferrer)
		usersGroup.GET("/:id/status", userAPI.GetUserStatus)
		usersGroup.GET("/leaderboard", userAPI.GetLeaderboard)
		usersGroup.POST("/:id/task/complete", taskAPI.CompleteTask)
	}

	tasksGroup := app.router.Group("/tasks")
	tasksGroup.Use(authMiddleware)
	{
		tasksGroup.GET("/active", taskAPI.GetActive)
	}

	logger.Info("Routes initialized")
	return nil
}

func (app *App) initHTTPServer(ctx context.Context) error {
	addr := fmt.Sprintf("%s:%s", app.cfg.App.Host, app.cfg.App.Port)

	readTimeout := time.Duration(app.cfg.App.ReadTimeoutSec) * time.Second
	if readTimeout <= 0 {
		readTimeout = 15 * time.Second
	}

	writeTimeout := time.Duration(app.cfg.App.WriteTimeoutSec) * time.Second
	if writeTimeout <= 0 {
		writeTimeout = 15 * time.Second
	}

	idleTimeout := time.Duration(app.cfg.App.IdleTimeoutSec) * time.Second
	if idleTimeout <= 0 {
		idleTimeout = 60 * time.Second
	}

	app.httpServer = &http.Server{
		Addr:         addr,
		Handler:      app.router,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}

	closer.AddNamed("HTTP server", func(ctx context.Context) error {
		logger.Info("Stopping HTTP server")
		return app.httpServer.Shutdown(ctx)
	})

	logger.Info("HTTP server initialized", zap.String("address", addr))
	return nil
}

func (app *App) runHTTPServer(_ context.Context) error {
	addr := fmt.Sprintf("%s:%s", app.cfg.App.Host, app.cfg.App.Port)
	logger.Info("HTTP server listening", zap.String("address", addr))

	if err := app.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}
