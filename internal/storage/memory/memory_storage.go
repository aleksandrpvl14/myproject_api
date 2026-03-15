package memory

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"myproject_api/internal/domain"
	"myproject_api/internal/storage"
)

type MemoryStorage struct {
	tasks map[string]*domain.Task
	mu    sync.RWMutex
}

func New() *MemoryStorage {
	return &MemoryStorage{
		tasks: make(map[string]*domain.Task),
	}
}

func (s *MemoryStorage) Create(_ context.Context, task *domain.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task.ID == "" {
		task.ID = generateID()
	}

	now := time.Now().UTC()
	task.CreatedAt = now
	task.UpdatedAt = now
	if task.Status == "" {
		task.Status = domain.StatusActive
	}

	s.tasks[task.ID] = task
	return nil
}

func (s *MemoryStorage) GetByID(_ context.Context, id string) (*domain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return task, nil
}

func (s *MemoryStorage) GetAll(_ context.Context, statusFilter *domain.TaskStatus) ([]*domain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*domain.Task
	for _, task := range s.tasks {
		if statusFilter == nil || task.Status == *statusFilter {
			result = append(result, task)
		}
	}
	return result, nil
}

func (s *MemoryStorage) Update(_ context.Context, id string, updates map[string]interface{}) (*domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[id]
	if !ok {
		return nil, storage.ErrNotFound
	}

	if title, ok := updates["title"].(string); ok && title != "" {
		task.Title = title
	}
	if desc, ok := updates["description"].(string); ok {
		task.Description = desc
	}
	if status, ok := updates["status"].(string); ok {
		switch status {
		case string(domain.StatusActive), string(domain.StatusCompleted):
			task.Status = domain.TaskStatus(status)
		}
	}

	task.UpdatedAt = time.Now().UTC()
	s.tasks[id] = task

	return task, nil
}

func (s *MemoryStorage) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return storage.ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + fmt.Sprintf("%d", rand.Intn(10000))
}
