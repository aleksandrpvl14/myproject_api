package storage

import (
	"context"
	"errors"

	"myproject_api/internal/domain"
)

var (
	ErrNotFound = errors.New("task not found")
)

type TaskStorage interface {
	Create(ctx context.Context, task *domain.Task) error
	GetByID(ctx context.Context, id string) (*domain.Task, error)
	GetAll(ctx context.Context, statusFilter *domain.TaskStatus) ([]*domain.Task, error)
	Update(ctx context.Context, id string, updates map[string]interface{}) (*domain.Task, error)
	Delete(ctx context.Context, id string) error
}
