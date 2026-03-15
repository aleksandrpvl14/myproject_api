package service

import (
	"context"
	"errors"

	"myproject_api/internal/domain"
	"myproject_api/internal/storage"
)

type TaskService struct {
	storage storage.TaskStorage
}

func NewTaskService(st storage.TaskStorage) *TaskService {
	return &TaskService{storage: st}
}

func (s *TaskService) CreateTask(ctx context.Context, title, description string) (*domain.Task, error) {
	if title == "" {
		return nil, errors.New("title is required")
	}

	task := &domain.Task{
		Title:       title,
		Description: description,
	}

	if err := s.storage.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) GetTask(ctx context.Context, id string) (*domain.Task, error) {
	return s.storage.GetByID(ctx, id)
}

func (s *TaskService) ListTasks(ctx context.Context, status *domain.TaskStatus) ([]*domain.Task, error) {
	return s.storage.GetAll(ctx, status)
}

func (s *TaskService) UpdateTask(ctx context.Context, id string, updates map[string]interface{}) (*domain.Task, error) {
	return s.storage.Update(ctx, id, updates)
}

func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	return s.storage.Delete(ctx, id)
}
