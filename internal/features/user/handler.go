package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go-gin-postgres/internal/common/utils"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, "Invalid request", err.Error())
		return
	}

	user, err := h.service.CreateUser(&req)
	if err != nil {
		if _, ok := err.(*ConflictError); ok {
			utils.RespondError(c, http.StatusConflict, "User already exists", err.Error())
			return
		}
		utils.RespondInternalError(c, "Failed to create user", err.Error())
		return
	}

	response := UserResponse{
		ID:        user.ID.String(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.String(),
		UpdatedAt: user.UpdatedAt.String(),
	}

	utils.RespondCreated(c, "User created successfully", response)
}

func (h *Handler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondBadRequest(c, "Invalid user ID", err.Error())
		return
	}

	user, err := h.service.GetUser(id)
	if err != nil {
		utils.RespondNotFound(c, "User not found")
		return
	}

	response := UserResponse{
		ID:        user.ID.String(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.String(),
		UpdatedAt: user.UpdatedAt.String(),
	}

	utils.RespondOK(c, "User retrieved successfully", response)
}

func (h *Handler) ListUsers(c *gin.Context) {
	users, err := h.service.ListUsers()
	if err != nil {
		utils.RespondInternalError(c, "Failed to list users", err.Error())
		return
	}

	var responses []UserResponse
	for _, user := range users {
		responses = append(responses, UserResponse{
			ID:        user.ID.String(),
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.String(),
			UpdatedAt: user.UpdatedAt.String(),
		})
	}

	utils.RespondOK(c, "Users retrieved successfully", responses)
}

func (h *Handler) UpdateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondBadRequest(c, "Invalid user ID", err.Error())
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, "Invalid request", err.Error())
		return
	}

	user, err := h.service.UpdateUser(id, &req)
	if err != nil {
		utils.RespondNotFound(c, "User not found")
		return
	}

	response := UserResponse{
		ID:        user.ID.String(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.String(),
		UpdatedAt: user.UpdatedAt.String(),
	}

	utils.RespondOK(c, "User updated successfully", response)
}

func (h *Handler) DeleteUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.RespondBadRequest(c, "Invalid user ID", err.Error())
		return
	}

	err = h.service.DeleteUser(id)
	if err != nil {
		utils.RespondInternalError(c, "Failed to delete user", err.Error())
		return
	}

	utils.RespondOK(c, "User deleted successfully", nil)
}