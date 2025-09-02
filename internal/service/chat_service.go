package service

import (
	"errors"

	"backend-server/internal/model"
	"backend-server/internal/repository"
)

type ChatService struct {
	chatRepo *repository.ChatRepository
	userRepo *repository.UserRepository
}

func NewChatService(chatRepo *repository.ChatRepository, userRepo *repository.UserRepository) *ChatService {
	return &ChatService{
		chatRepo: chatRepo,
		userRepo: userRepo,
	}
}

func (s *ChatService) StartChat(userID1, userID2 string) (*model.Chat, error) {
	// Validate users exist
	user1, err := s.userRepo.FindByID(userID1)
	if err != nil {
		return nil, err
	}
	if user1 == nil {
		return nil, errors.New("user1 not found")
	}

	user2, err := s.userRepo.FindByID(userID2)
	if err != nil {
		return nil, err
	}
	if user2 == nil {
		return nil, errors.New("user2 not found")
	}

	// Create or get existing chat
	chat, err := s.chatRepo.CreateChat([]string{userID1, userID2})
	if err != nil {
		return nil, err
	}

	return chat, nil
}

func (s *ChatService) GetUserChats(userID string) ([]model.Chat, error) {
	return s.chatRepo.GetUserChats(userID)
}

func (s *ChatService) SendMessage(chatID, senderID, content string) error {
	msg := &model.Message{
		ChatID:   chatID,
		SenderID: senderID,
		Content:  content,
	}

	return s.chatRepo.AddMessage(msg)
}

func (s *ChatService) GetMessages(chatID string, limit int64) ([]model.Message, error) {
	return s.chatRepo.GetMessages(chatID, limit)
}
