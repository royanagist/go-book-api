package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"go.uber.org/zap"

	"github.com/royanagist/go-book-api/book-service/controller"
	"github.com/royanagist/go-book-api/book-service/repository"
	"github.com/royanagist/go-book-api/book-service/service"
	"github.com/royanagist/go-book-api/pkg/config"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, using system environment variables")
	}

	// Initialize logger
	zapLogger, err := config.NewLogger()
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}
	defer zapLogger.Sync()

	zapLogger.Info("Starting Book Service API...")

	// Initialize database connection
	db, err := config.NewDatabaseConnection(zapLogger)
	if err != nil {
		zapLogger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Initialize repository
	bookRepo := repository.NewBookRepository(db)

	// Initialize service
	bookService := service.NewBookService(bookRepo, zapLogger)

	// Initialize controller
	bookController := controller.NewBookController(bookService, zapLogger)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName:      getEnv("APP_NAME", "Book Service API"),
		ErrorHandler: customErrorHandler(zapLogger),
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "book-service",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// API Routes
	api := app.Group("/api/v1")

	// Book routes
	books := api.Group("/books")
	books.Post("/", bookController.Create)
	books.Get("/", bookController.GetAll)
	books.Get("/:id", bookController.GetByID)
	books.Put("/:id", bookController.Update)
	books.Delete("/:id", bookController.Delete)

	// Start server
	port := getEnv("SERVER_PORT", "8080")
	go func() {
		if err := app.Listen(":" + port); err != nil {
			zapLogger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	zapLogger.Info("Server started successfully", zap.String("port", port))

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	zapLogger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		zapLogger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	zapLogger.Info("Server exited properly")
}

func customErrorHandler(logger *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError

		if e, ok := err.(*fiber.Error); ok {
			code = e.Code
		}

		logger.Error("Request error",
			zap.Int("status", code),
			zap.String("path", c.Path()),
			zap.Error(err),
		)

		return c.Status(code).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
