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

// CreateUser godoc
// @Summary      Create a user
// @Description  Create a new company user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      CreateUserRequest  true  "User payload"
// @Success      201   {object}  utils.Response
// @Failure      400   {object}  utils.Response
// @Failure      409   {object}  utils.Response
// @Failure      500   {object}  utils.Response
// @Router       /users [post]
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

// GetUser godoc
// @Summary      Get a user
// @Description  Get a single user by ID
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID (UUID)"
// @Success      200  {object}  utils.Response
// @Failure      400  {object}  utils.Response
// @Failure      404  {object}  utils.Response
// @Router       /users/{id} [get]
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

// ListUsers godoc
// @Summary      List users
// @Description  List all company users
// @Tags         users
// @Produce      json
// @Success      200  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /users [get]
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

// UpdateUser godoc
// @Summary      Update a user
// @Description  Update an existing user by ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "User ID (UUID)"
// @Param        user  body      UpdateUserRequest  true  "User payload"
// @Success      200   {object}  utils.Response
// @Failure      400   {object}  utils.Response
// @Failure      404   {object}  utils.Response
// @Router       /users/{id} [put]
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

// DeleteUser godoc
// @Summary      Delete a user
// @Description  Delete a user by ID
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID (UUID)"
// @Success      200  {object}  utils.Response
// @Failure      400  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /users/{id} [delete]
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