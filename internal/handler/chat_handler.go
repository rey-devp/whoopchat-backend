package handler

import (
	"backend-server/internal/service"
	"backend-server/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

type ChatHandler struct {
	chatService *service.ChatService
}

func NewChatHandler(chatService *service.ChatService) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
	}
}

type startChatRequest struct {
	UserID string `json:"user_id"`
}

func (h *ChatHandler) StartChat(c *fiber.Ctx) error {
	var req startChatRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, "Invalid request body", fiber.StatusBadRequest)
	}

	if req.UserID == "" {
		return utils.SendError(c, "User ID is required", fiber.StatusBadRequest)
	}

	currentUserID := c.Locals("userID").(string)
	if currentUserID == req.UserID {
		return utils.SendError(c, "Cannot start chat with yourself", fiber.StatusBadRequest)
	}

	chat, err := h.chatService.StartChat(currentUserID, req.UserID)
	if err != nil {
		return utils.SendError(c, err.Error(), fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Chat started successfully", chat)
}

type sendMessageRequest struct {
	Content string `json:"content"`
}

func (h *ChatHandler) SendMessage(c *fiber.Ctx) error {
	chatID := c.Params("chat_id")
	if chatID == "" {
		return utils.SendError(c, "Chat ID is required", fiber.StatusBadRequest)
	}

	var req sendMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, "Invalid request body", fiber.StatusBadRequest)
	}

	if req.Content == "" {
		return utils.SendError(c, "Message content is required", fiber.StatusBadRequest)
	}

	currentUserID := c.Locals("userID").(string)
	err := h.chatService.SendMessage(chatID, currentUserID, req.Content)
	if err != nil {
		return utils.SendError(c, "Failed to send message", fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Message sent successfully", nil)
}

func (h *ChatHandler) GetMessages(c *fiber.Ctx) error {
	chatID := c.Params("chat_id")
	if chatID == "" {
		return utils.SendError(c, "Chat ID is required", fiber.StatusBadRequest)
	}

	messages, err := h.chatService.GetMessages(chatID, 50) // Limit to last 50 messages
	if err != nil {
		return utils.SendError(c, "Failed to get messages", fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Messages retrieved successfully", messages)
}

func (h *ChatHandler) GetUserChats(c *fiber.Ctx) error {
	currentUserID := c.Locals("userID").(string)

	chats, err := h.chatService.GetUserChats(currentUserID)
	if err != nil {
		return utils.SendError(c, "Failed to get chats", fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Chats retrieved successfully", chats)
}
