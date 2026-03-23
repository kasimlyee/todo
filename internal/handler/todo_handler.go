package handler

import (
	"net/http"
	"todo-app/internal/services"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	svc *services.TodoService
}

func NewTodoHandler(s *services.TodoService) *TodoHandler {
	return &TodoHandler{svc: s}
}

func (h *TodoHandler) GetTodos(c *gin.Context) {
	todos, _ := h.svc.ListAll()
	c.JSON(http.StatusOK, todos)
}
