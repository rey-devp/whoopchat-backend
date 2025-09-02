package service

import (
	"errors"
	"time"

	"backend-server/internal/model"
	"backend-server/internal/repository"
)

type GroupService struct {
	groupRepo *repository.GroupRepository
	userRepo  *repository.UserRepository
}

func NewGroupService(groupRepo *repository.GroupRepository, userRepo *repository.UserRepository) *GroupService {
	return &GroupService{
		groupRepo: groupRepo,
		userRepo:  userRepo,
	}
}

// CreateGroup membuat grup baru
func (s *GroupService) CreateGroup(name string, creatorID string, memberIDs []string) (*model.Group, error) {
	// Validate creator
	creator, err := s.userRepo.FindByID(creatorID)
	if err != nil {
		return nil, err
	}
	if creator == nil {
		return nil, errors.New("creator not found")
	}

	// Validate members
	allMembers := append([]string{creatorID}, memberIDs...)
	for _, memberID := range memberIDs {
		member, err := s.userRepo.FindByID(memberID)
		if err != nil {
			return nil, err
		}
		if member == nil {
			return nil, errors.New("member not found: " + memberID)
		}
	}

	group := &model.Group{
		Name:      name,
		Members:   allMembers,
		CreatedAt: time.Now().Unix(),
	}

	err = s.groupRepo.CreateGroup(group)
	if err != nil {
		return nil, err
	}

	return group, nil
}

// GetGroupByID mengambil grup berdasarkan ID
func (s *GroupService) GetGroupByID(groupID string) (*model.Group, error) {
	return s.groupRepo.GetGroupByID(groupID)
}

// GetUserGroups mengambil semua grup yang dimiliki user
func (s *GroupService) GetUserGroups(userID string) ([]model.Group, error) {
	return s.groupRepo.GetUserGroups(userID)
}

// AddMember menambahkan anggota ke grup
func (s *GroupService) AddMember(groupID, userID string, requesterID string) error {
	// Verify group exists and requester is a member
	group, err := s.groupRepo.GetGroupByID(groupID)
	if err != nil {
		return err
	}
	if group == nil {
		return errors.New("group not found")
	}

	// Check if requester is a member
	isMember := false
	for _, memberID := range group.Members {
		if memberID == requesterID {
			isMember = true
			break
		}
	}
	if !isMember {
		return errors.New("unauthorized: not a group member")
	}

	// Verify user exists
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	return s.groupRepo.AddMember(groupID, userID)
}

// RemoveMember menghapus anggota dari grup
func (s *GroupService) RemoveMember(groupID, userID string, requesterID string) error {
	// Verify group exists and requester is a member
	group, err := s.groupRepo.GetGroupByID(groupID)
	if err != nil {
		return err
	}
	if group == nil {
		return errors.New("group not found")
	}

	// Check if requester is a member
	isMember := false
	for _, memberID := range group.Members {
		if memberID == requesterID {
			isMember = true
			break
		}
	}
	if !isMember {
		return errors.New("unauthorized: not a group member")
	}

	return s.groupRepo.RemoveMember(groupID, userID)
}

// SendGroupMessage mengirim pesan ke grup
func (s *GroupService) SendGroupMessage(groupID string, senderID string, content string) error {
	// Verify group exists and sender is a member
	group, err := s.groupRepo.GetGroupByID(groupID)
	if err != nil {
		return err
	}
	if group == nil {
		return errors.New("group not found")
	}

	// Check if sender is a member
	isMember := false
	for _, memberID := range group.Members {
		if memberID == senderID {
			isMember = true
			break
		}
	}
	if !isMember {
		return errors.New("unauthorized: not a group member")
	}

	msg := &model.GroupMessage{
		GroupID:   groupID,
		SenderID:  senderID,
		Content:   content,
		Timestamp: time.Now().Unix(),
	}

	return s.groupRepo.AddGroupMessage(msg)
}

// GetGroupMessages mengambil pesan-pesan dalam grup
func (s *GroupService) GetGroupMessages(groupID string, userID string) ([]model.GroupMessage, error) {
	// Verify group exists and user is a member
	group, err := s.groupRepo.GetGroupByID(groupID)
	if err != nil {
		return nil, err
	}
	if group == nil {
		return nil, errors.New("group not found")
	}

	// Check if user is a member
	isMember := false
	for _, memberID := range group.Members {
		if memberID == userID {
			isMember = true
			break
		}
	}
	if !isMember {
		return nil, errors.New("unauthorized: not a group member")
	}

	return s.groupRepo.GetGroupMessages(groupID, 50) // Limit to last 50 messages
}

// UpdateGroupName memperbarui nama grup
func (s *GroupService) UpdateGroupName(groupID string, newName string, requesterID string) error {
	// Verify group exists and requester is a member
	group, err := s.groupRepo.GetGroupByID(groupID)
	if err != nil {
		return err
	}
	if group == nil {
		return errors.New("group not found")
	}

	// Check if requester is a member
	isMember := false
	for _, memberID := range group.Members {
		if memberID == requesterID {
			isMember = true
			break
		}
	}
	if !isMember {
		return errors.New("unauthorized: not a group member")
	}

	return s.groupRepo.UpdateGroupName(groupID, newName)
}
