package handler

// Handlers menyimpan semua handler aplikasi
type Handlers struct {
	AuthHandler  *AuthHandler
	ChatHandler  *ChatHandler
	GroupHandler *GroupHandler
}

// NewHandlers membuat instance baru dari Handlers
func NewHandlers(authHandler *AuthHandler, chatHandler *ChatHandler, groupHandler *GroupHandler) *Handlers {
	return &Handlers{
		AuthHandler:  authHandler,
		ChatHandler:  chatHandler,
		GroupHandler: groupHandler,
	}
}
