package handler

import (
	"errors"
	"strconv"

	"github.com/andumpangestu/golang-rest-api/internal/dto"
	"github.com/andumpangestu/golang-rest-api/internal/service"
	"github.com/andumpangestu/golang-rest-api/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	service   service.UserService
	jwtSecret string
	jwtExpire int
}

func NewUserHandler(service service.UserService, jwtSecret string, jwtExpire int) *UserHandler {
	return &UserHandler{
		service:   service,
		jwtSecret: jwtSecret,
		jwtExpire: jwtExpire,
	}
}

// Register godoc
// @Summary Register new user
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Register Request"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	user, err := h.service.Register(req)
	if err != nil {
		response.Error(c, 400, "Failed to register user", err.Error())
		return
	}

	userResp := dto.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     user.Role,
		IsActive: user.IsActive,
	}

	response.Success(c, 201, "User registered successfully", userResp)
}

// Login godoc
// @Summary Login user
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login Request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	loginResp, err := h.service.Login(req, h.jwtSecret, h.jwtExpire)
	if err != nil {
		response.Error(c, 401, "Login failed", err.Error())
		return
	}

	response.Success(c, 200, "Login successful", loginResp)
}

// GetProfile godoc
// @Summary Get user profile
// @Tags users
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /users/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	
	user, err := h.service.GetByID(userID.(uint))
	if err != nil {
		response.Error(c, 404, "User not found", err.Error())
		return
	}

	userResp := dto.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     user.Role,
		IsActive: user.IsActive,
	}

	response.Success(c, 200, "Profile retrieved successfully", userResp)
}

// GetByID godoc
// @Summary Get user by ID
// @Tags users
// @Security BearerAuth
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, 400, "Invalid user ID", err.Error())
		return
	}

	user, err := h.service.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, 404, "User not found", nil)
			return
		}
		response.Error(c, 500, "Failed to get user", err.Error())
		return
	}

	userResp := dto.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     user.Role,
		IsActive: user.IsActive,
	}

	response.Success(c, 200, "User retrieved successfully", userResp)
}

// GetAll godoc
// @Summary Get all users
// @Tags users
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Response
// @Router /users [get]
func (h *UserHandler) GetAll(c *gin.Context) {
	users, err := h.service.GetAll()
	if err != nil {
		response.Error(c, 500, "Failed to get users", err.Error())
		return
	}

	var usersResp []dto.UserResponse
	for _, user := range users {
		usersResp = append(usersResp, dto.UserResponse{
			ID:       user.ID,
			Name:     user.Name,
			Email:    user.Email,
			Role:     user.Role,
			IsActive: user.IsActive,
		})
	}

	response.Success(c, 200, "Users retrieved successfully", usersResp)
}

// Update godoc
// @Summary Update user
// @Tags users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param request body dto.UpdateUserRequest true "Update Request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, 400, "Invalid user ID", err.Error())
		return
	}

	// Check if user can only update their own profile
	userID, _ := c.Get("user_id")
	role, _ := c.Get("role")
	
	if role != "admin" && userID.(uint) != uint(id) {
		response.Error(c, 403, "You can only update your own profile", nil)
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	user, err := h.service.Update(uint(id), req)
	if err != nil {
		response.Error(c, 400, "Failed to update user", err.Error())
		return
	}

	userResp := dto.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     user.Role,
		IsActive: user.IsActive,
	}

	response.Success(c, 200, "User updated successfully", userResp)
}

// ChangePassword godoc
// @Summary Change password
// @Tags users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.ChangePasswordRequest true "Change Password Request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /users/change-password [post]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	if err := h.service.ChangePassword(userID.(uint), req); err != nil {
		response.Error(c, 400, "Failed to change password", err.Error())
		return
	}

	response.Success(c, 200, "Password changed successfully", nil)
}

// Delete godoc
// @Summary Delete user
// @Tags users
// @Security BearerAuth
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, 400, "Invalid user ID", err.Error())
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		response.Error(c, 500, "Failed to delete user", err.Error())
		return
	}

	response.Success(c, 200, "User deleted successfully", nil)
}