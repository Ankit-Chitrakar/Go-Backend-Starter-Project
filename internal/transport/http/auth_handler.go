package http

import (
	"net/http"

	"github.com/Ankit-Chitrakar/todo-app/internal/core/domain"
	"github.com/Ankit-Chitrakar/todo-app/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService ports.AuthService
}

func NewAuthHandler(authService ports.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) RegisterRoutes(rg *gin.RouterGroup) {
	auth := rg.Group("/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
	}
}

// DTO
type RegisterRequest struct {
	Email    string      `json:"email" binding:"required,email"`
	Password string      `json:"password" binding:"required,min=8"`
	FullName string      `json:"full_name" binding:"required,min=3"`
	Role     domain.Role `json:"role"`
}

type LoginRequest struct {
	Email    string      `json:"email" binding:"required,email"`
	Password string      `json:"password" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if req.Email == "" || req.Password == "" || req.FullName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Email, Password and Full name are required fields",
		})
		return
	}

	if req.Role == "" {
		req.Role = domain.RoleUser
	}

	if req.Role != domain.RoleUser && req.Role != domain.RoleAdmin {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid role specified",
		})
		return
	}

	user, err := h.authService.Register(c.Request.Context(), req.Email, req.Password, req.FullName, req.Role)
	if err != nil {
		if err.Error() == "email already exists" {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "user registered successfully",
		"data": gin.H{
			"id": user.ID,
			"email": user.Email,
			"full_name": user.FullName,
			"role": user.Role,
			"created_at": user.CreatedAt,
		},
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	tokens, user, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if err.Error() == "invalid credentials" {
			c.JSON(http.StatusUnauthorized, gin.H{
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
		"status": "login successfully",
		"data": gin.H{
			"user": gin.H{
				"id": user.ID,
				"email": user.Email,
				"full_name": user.FullName,
				"role": user.Role,
			},
			"tokens": tokens,
		},
	})

}