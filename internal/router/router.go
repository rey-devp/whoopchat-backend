package router

import (
	"backend-server/internal/handler"
	"backend-server/internal/middleware"
	"backend-server/internal/websocket"

	"github.com/gofiber/fiber/v2"
	fiberws "github.com/gofiber/websocket/v2"
)

type Router struct {
	app      *fiber.App
	handlers *handler.Handlers
}

// NewRouter membuat instance router baru
func NewRouter(app *fiber.App, handlers *handler.Handlers) *Router {
	return &Router{
		app:      app,
		handlers: handlers,
	}
}

// SetupRoutes mengatur semua rute aplikasi
func SetupRoutes(app *fiber.App, handlers *handler.Handlers) {
	router := NewRouter(app, handlers)
	
	// API routes with version
	api := app.Group("/api/v1")

	// Setup individual route groups
	router.setupAuthRoutes(api)
	router.setupUserRoutes(api)
	router.setupChatRoutes(api)
	router.setupGroupRoutes(api)
	router.setupWebSocketRoutes()
}

// setupAuthRoutes mengatur rute autentikasi
func (r *Router) setupAuthRoutes(router fiber.Router) {
	auth := router.Group("/auth")
	auth.Post("/register", r.handlers.AuthHandler.Register)
	auth.Post("/login", r.handlers.AuthHandler.Login)
}

// setupUserRoutes mengatur rute pengguna
func (r *Router) setupUserRoutes(router fiber.Router) {
	users := router.Group("/users")
	users.Use(middleware.AuthMiddleware())
	users.Get("/me", r.handlers.AuthHandler.GetProfile)
	users.Get("/search", r.handlers.AuthHandler.SearchUsers)
}

// setupChatRoutes mengatur rute chat
func (r *Router) setupChatRoutes(router fiber.Router) {
	chats := router.Group("/chats")
	chats.Use(middleware.AuthMiddleware())
	chats.Post("/start", r.handlers.ChatHandler.StartChat)
	chats.Get("/", r.handlers.ChatHandler.GetUserChats)
	chats.Get("/:chat_id/messages", r.handlers.ChatHandler.GetMessages)
	chats.Post("/:chat_id/messages", r.handlers.ChatHandler.SendMessage)
}

// setupGroupRoutes mengatur rute grup
func (r *Router) setupGroupRoutes(router fiber.Router) {
	groups := router.Group("/groups")
	groups.Use(middleware.AuthMiddleware())
	
	// Group management
	groups.Post("/create", r.handlers.GroupHandler.CreateGroup)
	groups.Get("/", r.handlers.GroupHandler.GetUserGroups)
	groups.Put("/:group_id/name", r.handlers.GroupHandler.UpdateGroupName)
	
	// Member management
	groups.Post("/:group_id/members", r.handlers.GroupHandler.AddMember)
	groups.Delete("/:group_id/members/:user_id", r.handlers.GroupHandler.RemoveMember)
	
	// Messages
	groups.Get("/:group_id/messages", r.handlers.GroupHandler.GetGroupMessages)
	groups.Post("/:group_id/messages", r.handlers.GroupHandler.SendGroupMessage)
}

// setupWebSocketRoutes mengatur rute WebSocket
func (r *Router) setupWebSocketRoutes() {
	// Middleware untuk autentikasi WebSocket
	r.app.Use("/ws", middleware.AuthMiddleware())
	
	// Middleware untuk upgrade ke WebSocket
	r.app.Use("/ws", func(c *fiber.Ctx) error {
		if fiberws.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	// Handler WebSocket
	r.app.Get("/ws", fiberws.New(websocket.HandleWebSocket, fiberws.Config{
		EnableCompression: true,
	}))
}
