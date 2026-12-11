package repository

import "context"

type Repository interface {
	createTodo(ctx context.Context, todo Todo) (Todo, error)
	
}