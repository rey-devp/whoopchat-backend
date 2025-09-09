package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"backend-server/internal/config"
	"backend-server/internal/handler"
	"backend-server/internal/repository"
	"backend-server/internal/router"
	"backend-server/internal/service"
	"backend-server/internal/websocket" // Import package websocket

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Connect to MongoDB
	db := config.ConnectDB()

	// Handle database connection cleanup
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		log.Println("Closing database connection...")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := db.Client().Disconnect(ctx); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	// Inisialisasi WebSocket Manager dan Handlers
	wsManager := websocket.NewManager()
	chatWSHandler := websocket.NewChatHandler(wsManager.GetServer())
	wsManager.RegisterChatHandlers(chatWSHandler)
	defer wsManager.GetServer().Close() // Pastikan WebSocket server ditutup

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	chatRepo := repository.NewChatRepository(db)
	groupRepo := repository.NewGroupRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo)
	chatService := service.NewChatService(chatRepo, userRepo)
	groupService := service.NewGroupService(groupRepo, userRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	chatHandler := handler.NewChatHandler(chatService)
	groupHandler := handler.NewGroupHandler(groupService)
	handlers := handler.NewHandlers(authHandler, chatHandler, groupHandler)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"error":   err.Error(),
			})
		},
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 10,
	})

	// Middleware
	app.Use(recover.New())  // Recover from panics
	app.Use(compress.New()) // Compress responses
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Join(config.GetAllowedOrigins(), ","),
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
	}))

	// Setup routes, termasuk rute WebSocket
	router.SetupRoutes(app, handlers, wsManager)

	// Start server with graceful shutdown
	go func() {
		if err := app.Listen(":8080"); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Received interrupt signal, shutting down...")
	if err := app.Shutdown(); err != nil {
		log.Printf("Error shutting down server: %v", err)
	}

	log.Println("Server gracefully stopped")
}