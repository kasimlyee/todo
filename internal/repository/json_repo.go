package repository

import (
	"encoding/json"
	"os"
	"todo-app/internal/domain"
)

type jsonRepo struct {
	filePath string
}

func NewJsonRepo(path string) domain.TodoRepo {
	return &jsonRepo{filePath: path}
}

func (r *jsonRepo) GetAll() ([]domain.Todo, error) {
	file, _ := os.ReadFile(r.filePath)
	var todos []domain.Todo
	json.Unmarshal(file, &todos)
	return todos, nil
}

func (r *jsonRepo) Save(todos []domain.Todo) error {
	data, _ := json.MarshalIndent(todos, "", " ")
	return os.WriteFile(r.filePath, data, 0644)
}
