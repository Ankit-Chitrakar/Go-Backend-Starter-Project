package http

import (
	"net/http"
	"strconv"

	"github.com/Ankit-Chitrakar/todo-app/internal/core/ports"
	"github.com/Ankit-Chitrakar/todo-app/internal/middleware"
	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
    svc ports.TodoService
}

func NewTodoHandler(svc ports.TodoService) *TodoHandler {
    return &TodoHandler{svc: svc}
}

func (h *TodoHandler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
    todos := rg.Group("/todos")
    todos.Use(authMiddleware.Authenticate()) 
    {
        todos.POST("", h.Create)
        todos.GET("", h.GetAll)
        todos.GET("/:id", h.GetOne)
        todos.PATCH("/:id/complete", h.MarkTodoAsCompleted)
        todos.PATCH("/:id/title", h.ModifyTitle)
        todos.DELETE("/:id", h.DeleteTodo)
    }
}

type CreateRequest struct {
    Title string `json:"title" binding:"required,min=3"`
}

func (h *TodoHandler) Create(c *gin.Context) {
    // 1. Extract User from Context (Set by Auth Middleware)
    userID, exists := middleware.GetUserID(c)
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }

    var req CreateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // 2. Pass userID to Service
    todo, err := h.svc.Create(c.Request.Context(), userID, req.Title)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"status": "Todo created successfully", "data": todo})
}

func (h *TodoHandler) GetOne(c *gin.Context) {
    userID, exists := middleware.GetUserID(c)
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }
    isAdmin := middleware.IsAdmin(c)

    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
        return
    }

    todo, err := h.svc.Get(c.Request.Context(), id, userID, isAdmin)
    if err != nil {
        // Simple logic: if error message contains "unauthorized", return 403, else 404/500
        if err.Error() == "unauthorized: you do not own this todo" {
             c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
             return
        }
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()}) // Likely not found
        return
    }

    c.JSON(http.StatusOK, gin.H{"status": "Success", "data": todo})
}

func (h *TodoHandler) GetAll(c *gin.Context) {
    userID, exists := middleware.GetUserID(c)
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }
    isAdmin := middleware.IsAdmin(c)

    todos, err := h.svc.GetAll(c.Request.Context(), userID, isAdmin)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "Success", "data": todos})
}

func (h *TodoHandler) MarkTodoAsCompleted(c *gin.Context) {
    userID, exists := middleware.GetUserID(c)
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }
    isAdmin := middleware.IsAdmin(c)

    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
        return
    }

    todo, err := h.svc.MarkCompleted(c.Request.Context(), id, userID, isAdmin)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"status": "Todo marked as completed", "data": todo})
}

func (h *TodoHandler) ModifyTitle(c *gin.Context) {
    userID, exists := middleware.GetUserID(c)
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }
    isAdmin := middleware.IsAdmin(c)

    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
        return
    }
    var req CreateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    todo, err := h.svc.ModifyTitle(c.Request.Context(), id, req.Title, userID, isAdmin)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"status": "Modified title successfully", "data": todo})
}

func (h *TodoHandler) DeleteTodo(c *gin.Context) {
    userID, exists := middleware.GetUserID(c)
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }
    isAdmin := middleware.IsAdmin(c)

    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
        return
    }

    err = h.svc.Delete(c.Request.Context(), id, userID, isAdmin)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.Status(http.StatusNoContent)
}