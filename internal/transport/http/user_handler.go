package http

import (
	"net/http"
	"strconv"

	"github.com/Ankit-Chitrakar/todo-app/internal/core/domain"
	"github.com/Ankit-Chitrakar/todo-app/internal/core/ports"
	"github.com/Ankit-Chitrakar/todo-app/internal/middleware"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService ports.UserService
}

func NewUserHandler(userService ports.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	users := rg.Group("/users")
	users.Use(authMiddleware.Authenticate())
	{
		users.GET("/whoami", h.GetCurrentUser)
		users.GET("/:id", h.GetUser)
		users.PUT("/:id", h.UpdateUser)
		users.DELETE("/:id", h.DeleteUser)
		users.GET("", authMiddleware.RequireAdmin(), h.ListUsers)
	}
}

type UpdateUserRequest struct {
	Email    string      `json:"email" binding:"omitempty,email"`
	FullName string      `json:"full_name" binding:"omitempty,min=2"`
	Role     domain.Role `json:"role" binding:"omitempty"`
}

func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	user, err := h.userService.GetByID(c, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "Successfully fetched current user details",
		"data": user,
	})
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid user ID",
		})
		return
	}

	requestingUserID, _ := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)

	if !isAdmin && id != requestingUserID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "forbidden: you can only view your own profile",
		})
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   user,
	})
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid user ID",
		})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	requestingUserID, _ := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)

	existingUser, err := h.userService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user not found",
		})
		return
	}

	if req.Email != "" {
		existingUser.Email = req.Email
	}
	if req.FullName != "" {
		existingUser.FullName = req.FullName
	}
	if req.Role != "" {
		if !isAdmin {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "only admins can change user roles",
			})
			return
		}
		existingUser.Role = req.Role
	}

	updatedUser, err := h.userService.Update(c.Request.Context(), existingUser, requestingUserID, isAdmin)
	if err != nil {
		if err.Error() == "unauthorized: cannot update other users" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "user updated successfully",
		"data":   updatedUser,
	})
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid user ID",
		})
		return
	}

	requestingUserID, _ := middleware.GetUserID(c)
	isAdmin := middleware.IsAdmin(c)

	err = h.userService.Delete(c.Request.Context(), id, requestingUserID, isAdmin)
	if err != nil {
		if err.Error() == "unauthorized: cannot delete other users" || 
		   err.Error() == "admins cannot delete their own account" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "user deleted successfully",
	})
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	users, err := h.userService.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   users,
	})
}
