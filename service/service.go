package service

import (
	"context"
	
	"crud_api/model"
	"crud_api/repository"
)

type Service interface {
	CreateTodo(ctx context.Context, todo model.Todo) (model.Todo, error)
	ReadTodo(ctx context.Context, id int) (model.Todo, error)
	UpdateTodo(ctx context.Context, todo model.Todo) (model.Todo, error)
	DeleteTodo(ctx context.Context, id int) error
	ReadAllTodo(ctx context.Context) ([]model.Todo, error)
}

type todoService struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) Service {
	return &todoService{repo: repo}
}

func (s *todoService) CreateTodo(ctx context.Context, todo model.Todo) (model.Todo, error) {
	return s.repo.CreateTodo(ctx, todo)
}

func (s *todoService) ReadTodo(ctx context.Context, id int) (model.Todo, error) {
	return s.repo.ReadTodo(ctx, id)
}

func (s *todoService) UpdateTodo(ctx context.Context, todo model.Todo) (model.Todo, error) {
	return s.repo.UpdateTodo(ctx, todo)
}

func (s *todoService) DeleteTodo(ctx context.Context, id int) error {
	return s.repo.DeleteTodo(ctx, id)
}

func (s *todoService) ReadAllTodo(ctx context.Context) ([]model.Todo, error) {
	return s.repo.ReadAllTodo(ctx)
}
