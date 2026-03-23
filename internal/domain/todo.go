package domain

type Todo struct {
	Id        int    `json:"id"`
	Task      string `json:"task"`
	Completed bool   `hjson: "completed"`
}

type TodoRepo interface {
	GetAll() ([]Todo, error)
	Save(todos []Todo) error
}
