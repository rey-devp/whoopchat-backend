package handler

import (
	"backend-server/internal/service"
	"backend-server/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

type GroupHandler struct {
	groupService *service.GroupService
}

func NewGroupHandler(groupService *service.GroupService) *GroupHandler {
	return &GroupHandler{
		groupService: groupService,
	}
}

type createGroupRequest struct {
	Name      string   `json:"name"`
	MemberIDs []string `json:"member_ids"`
}

// CreateGroup menangani pembuatan grup baru
func (h *GroupHandler) CreateGroup(c *fiber.Ctx) error {
	var req createGroupRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, "Invalid request body", fiber.StatusBadRequest)
	}

	if req.Name == "" {
		return utils.SendError(c, "Group name is required", fiber.StatusBadRequest)
	}

	creatorID := c.Locals("userID").(string)
	group, err := h.groupService.CreateGroup(req.Name, creatorID, req.MemberIDs)
	if err != nil {
		return utils.SendError(c, err.Error(), fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Group created successfully", group)
}

// GetUserGroups menangani pengambilan daftar grup user
func (h *GroupHandler) GetUserGroups(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	groups, err := h.groupService.GetUserGroups(userID)
	if err != nil {
		return utils.SendError(c, "Failed to get groups", fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Groups retrieved successfully", groups)
}

type sendGroupMessageRequest struct {
	Content string `json:"content"`
}

// SendGroupMessage menangani pengiriman pesan ke grup
func (h *GroupHandler) SendGroupMessage(c *fiber.Ctx) error {
	groupID := c.Params("group_id")
	if groupID == "" {
		return utils.SendError(c, "Group ID is required", fiber.StatusBadRequest)
	}

	var req sendGroupMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, "Invalid request body", fiber.StatusBadRequest)
	}

	if req.Content == "" {
		return utils.SendError(c, "Message content is required", fiber.StatusBadRequest)
	}

	senderID := c.Locals("userID").(string)
	err := h.groupService.SendGroupMessage(groupID, senderID, req.Content)
	if err != nil {
		if err.Error() == "unauthorized: not a group member" {
			return utils.SendError(c, err.Error(), fiber.StatusForbidden)
		}
		return utils.SendError(c, err.Error(), fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Message sent successfully", nil)
}

// GetGroupMessages menangani pengambilan pesan grup
func (h *GroupHandler) GetGroupMessages(c *fiber.Ctx) error {
	groupID := c.Params("group_id")
	if groupID == "" {
		return utils.SendError(c, "Group ID is required", fiber.StatusBadRequest)
	}

	userID := c.Locals("userID").(string)
	messages, err := h.groupService.GetGroupMessages(groupID, userID)
	if err != nil {
		if err.Error() == "unauthorized: not a group member" {
			return utils.SendError(c, err.Error(), fiber.StatusForbidden)
		}
		return utils.SendError(c, err.Error(), fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Messages retrieved successfully", messages)
}

type addMemberRequest struct {
	UserID string `json:"user_id"`
}

// AddMember menangani penambahan anggota ke grup
func (h *GroupHandler) AddMember(c *fiber.Ctx) error {
	groupID := c.Params("group_id")
	if groupID == "" {
		return utils.SendError(c, "Group ID is required", fiber.StatusBadRequest)
	}

	var req addMemberRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, "Invalid request body", fiber.StatusBadRequest)
	}

	if req.UserID == "" {
		return utils.SendError(c, "User ID is required", fiber.StatusBadRequest)
	}

	requesterID := c.Locals("userID").(string)
	err := h.groupService.AddMember(groupID, req.UserID, requesterID)
	if err != nil {
		if err.Error() == "unauthorized: not a group member" {
			return utils.SendError(c, err.Error(), fiber.StatusForbidden)
		}
		return utils.SendError(c, err.Error(), fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Member added successfully", nil)
}

// RemoveMember menangani penghapusan anggota dari grup
func (h *GroupHandler) RemoveMember(c *fiber.Ctx) error {
	groupID := c.Params("group_id")
	if groupID == "" {
		return utils.SendError(c, "Group ID is required", fiber.StatusBadRequest)
	}

	userID := c.Params("user_id")
	if userID == "" {
		return utils.SendError(c, "User ID is required", fiber.StatusBadRequest)
	}

	requesterID := c.Locals("userID").(string)
	err := h.groupService.RemoveMember(groupID, userID, requesterID)
	if err != nil {
		if err.Error() == "unauthorized: not a group member" {
			return utils.SendError(c, err.Error(), fiber.StatusForbidden)
		}
		return utils.SendError(c, err.Error(), fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Member removed successfully", nil)
}

type updateGroupNameRequest struct {
	Name string `json:"name"`
}

// UpdateGroupName menangani pembaruan nama grup
func (h *GroupHandler) UpdateGroupName(c *fiber.Ctx) error {
	groupID := c.Params("group_id")
	if groupID == "" {
		return utils.SendError(c, "Group ID is required", fiber.StatusBadRequest)
	}

	var req updateGroupNameRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, "Invalid request body", fiber.StatusBadRequest)
	}

	if req.Name == "" {
		return utils.SendError(c, "Group name is required", fiber.StatusBadRequest)
	}

	requesterID := c.Locals("userID").(string)
	err := h.groupService.UpdateGroupName(groupID, req.Name, requesterID)
	if err != nil {
		if err.Error() == "unauthorized: not a group member" {
			return utils.SendError(c, err.Error(), fiber.StatusForbidden)
		}
		return utils.SendError(c, err.Error(), fiber.StatusInternalServerError)
	}

	return utils.SendSuccess(c, "Group name updated successfully", nil)
}
