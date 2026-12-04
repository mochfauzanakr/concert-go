package handler

import (
	"mime/multipart"
	"strconv"
	"strings"

	"concert-go/internal/domain/payload/request"
	"concert-go/internal/usecase"
	"concert-go/internal/util"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userUsecase *usecase.UserUsecase
}

func NewUserHandler(userUsecase *usecase.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: userUsecase}
}

func (h *UserHandler) InviteUser(c *gin.Context) {
	session, ok := requireSession(c)
	if !ok {
		return
	}

	var req request.InviteUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "Invalid input payload", err.Error())
		return
	}

	res, err := h.userUsecase.InviteUser(c.Request.Context(), session.UserID, session.RoleID, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondCreated(c, "Invitation sent successfully", res)
}

func (h *UserHandler) AcceptInvite(c *gin.Context) {
	var req request.AcceptInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "Invalid input payload", err.Error())
		return
	}

	if req.Token == "" {
		req.Token = c.Query("token")
	}
	if req.Token == "" {
		util.RespondBadRequest(c, "Invitation token is required", nil)
		return
	}

	user, err := h.userUsecase.AcceptInvite(c.Request.Context(), req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondCreated(c, "Account activated successfully", user)
}

func (h *UserHandler) ValidateInvite(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		util.RespondBadRequest(c, "Token query parameter is required", nil)
		return
	}

	res, err := h.userUsecase.ValidateInvite(c.Request.Context(), token)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondOK(c, "Invitation token is valid", res, nil)
}

func (h *UserHandler) GetUserDetail(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "user ID")
	if !ok {
		return
	}

	user, err := h.userUsecase.GetUserDetail(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondOK(c, "User fetched successfully", user, nil)
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	var roleID *int
	if rawRole := strings.TrimSpace(c.Query("roleId")); rawRole != "" {
		if id, err := strconv.Atoi(rawRole); err == nil {
			roleID = &id
		}
	}

	req := request.GetUserListRequest{
		BaseListParams: util.ParseBaseListParams(c),
		RoleID:         roleID,
		Status:         strings.TrimSpace(c.Query("status")),
	}

	res, err := h.userUsecase.GetAllUsers(c.Request.Context(), req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondOK(c, "Users fetched successfully", res.Items, &res.Pagination)
}

func (h *UserHandler) UpdateUserStatus(c *gin.Context) {
	session, ok := requireSession(c)
	if !ok {
		return
	}

	targetID, ok := parseUUIDParam(c, "id", "user ID")
	if !ok {
		return
	}

	var req request.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "Invalid input payload", err.Error())
		return
	}

	user, err := h.userUsecase.UpdateUserStatus(c.Request.Context(), session.UserID, session.RoleID, targetID, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondOK(c, "User status updated successfully", user, nil)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	session, ok := requireSession(c)
	if !ok {
		return
	}

	name := c.PostForm("name")
	var avatarHeader *multipart.FileHeader

	contentType := c.GetHeader("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		file, err := c.FormFile("avatar")
		if err == nil {
			avatarHeader = file
		}
	} else {
		var req request.UpdateProfileRequest
		if err := c.ShouldBindJSON(&req); err == nil && req.Name != "" {
			name = req.Name
		}
	}

	user, err := h.userUsecase.UpdateProfile(c.Request.Context(), session.UserID, name, avatarHeader)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondOK(c, "Profile updated successfully", user, nil)
}

func (h *UserHandler) AdminUpdateUser(c *gin.Context) {
	session, ok := requireSession(c)
	if !ok {
		return
	}

	targetID, ok := parseUUIDParam(c, "id", "user ID")
	if !ok {
		return
	}

	var req request.AdminUpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondBadRequest(c, "Invalid input payload", err.Error())
		return
	}

	user, err := h.userUsecase.AdminUpdateUser(c.Request.Context(), session.UserID, session.RoleID, targetID, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondOK(c, "User updated successfully", user, nil)
}
