package services

import "todo-app/internal/domain"

type TodoService struct {
	repo domain.TodoRepo
}

func NewTodoService(r domain.TodoRepo) *TodoService {
	return &TodoService{repo: r}
}

func (s *TodoService) ListAll() ([]domain.Todo, error) {
	return s.repo.GetAll()
}
