package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ganesh/go-user-api/config"
	"github.com/ganesh/go-user-api/db/sqlc"
	"github.com/ganesh/go-user-api/internal/handler"
	applogger "github.com/ganesh/go-user-api/internal/logger"
	"github.com/ganesh/go-user-api/internal/middleware"
	"github.com/ganesh/go-user-api/internal/repository"
	"github.com/ganesh/go-user-api/internal/routes"
	"github.com/ganesh/go-user-api/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	// 1. Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Initialize logger
	logger, err := applogger.New()
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// 3. Connect to database
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := pgxpool.New(ctx, cfg.DatabaseURL())
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer dbPool.Close()

	// Verify database connectivity
	if err := dbPool.Ping(ctx); err != nil {
		logger.Fatal("failed to ping database", zap.Error(err))
	}
	logger.Info("connected to database successfully")

	// 4. Initialize layers (dependency injection)
	queries := sqlc.New(dbPool)
	userRepo := repository.NewUserRepository(queries)
	userService := service.NewUserService(userRepo, logger)
	validate := validator.New()
	userHandler := handler.NewUserHandler(userService, validate, logger)

	// 5. Create Fiber app
	app := fiber.New(fiber.Config{
		// Don't print the Fiber banner for cleaner logs
		DisableStartupMessage: false,
		// Custom error handler for unmatched routes
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":   "error",
				"message": err.Error(),
			})
		},
	})

	// 6. Register middleware
	app.Use(recover.New())                    // Panic recovery (built-in Fiber)
	app.Use(middleware.RequestID())            // X-Request-Id header
	app.Use(middleware.RequestLogger(logger))  // Request duration logging

	// 7. Register routes
	routes.Setup(app, userHandler)

	// 8. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.ServerPort)
		logger.Info("starting server", zap.String("address", addr))
		if err := app.Listen(addr); err != nil {
			logger.Fatal("server failed to start", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	sig := <-quit
	logger.Info("shutting down server", zap.String("signal", sig.String()))

	// Give in-flight requests 10 seconds to complete
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		logger.Error("server forced to shutdown", zap.Error(err))
	}

	logger.Info("server stopped gracefully")
}
