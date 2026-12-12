package repository

import (
	"context"
	"crud_api/model"
	"sync"
	"time"
)

type Repository interface {
	CreateTodo(ctx context.Context, todo model.Todo) (model.Todo, error)
	ReadTodo(ctx context.Context, id int) (model.Todo, error)
	UpdateTodo(ctx context.Context, todo model.Todo) (model.Todo, error)
	DeleteTodo(ctx context.Context, id int) error
	ReadAllTodo(ctx context.Context) ([]model.Todo, error)
}

type inMemoryTodo struct {
	mtx    sync.Mutex
	todos  map[int]model.Todo
	nextId int
}

func NewRepository() Repository {
	return &inMemoryTodo{todos: make(map[int]model.Todo), nextId: 1}
}

func (r *inMemoryTodo) CreateTodo(ctx context.Context, todo model.Todo) (model.Todo, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	todo.ID = r.nextId
	r.nextId++
	todo.Created_at = time.Now()
	todo.Deleted_at = nil
	todo.Status = model.StatusTodo
	r.todos[todo.ID] = todo
	return todo, nil
}

func (r *inMemoryTodo) ReadTodo(ctx context.Context, id int) (model.Todo, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	todo, ok := r.todos[id]
	if !ok {
		return model.Todo{}, model.ErrTodoNotFound
	}
	return todo, nil
}

func (r *inMemoryTodo) UpdateTodo(ctx context.Context, todo model.Todo) (model.Todo, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	existing, ok := r.todos[todo.ID]
	if !ok {
		return model.Todo{}, model.ErrTodoNotFound
	}
	todo.Created_at = existing.Created_at
	r.todos[todo.ID] = todo
	return todo, nil
}

func (r *inMemoryTodo) DeleteTodo(ctx context.Context, id int) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if _, ok := r.todos[id]; !ok {
		return model.ErrTodoNotFound
	}
	delete(r.todos, id)
	return nil
}

func (r *inMemoryTodo) ReadAllTodo(ctx context.Context) ([]model.Todo, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	todos := make([]model.Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		todos = append(todos, todo)
	}
	return todos, nil
}
