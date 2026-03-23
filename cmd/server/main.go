package main

import (
	"todo-app/internal/handler"
	"todo-app/internal/repository"
	"todo-app/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	repo := repository.NewJsonRepo("storage.json")

	svc := services.NewTodoService(repo)

	h := handler.NewTodoHandler(svc)

	r := gin.Default()

	r.GET("/todos", h.GetTodos)

	r.Run(":8080")
}
