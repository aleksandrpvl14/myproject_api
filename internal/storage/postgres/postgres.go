package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"myproject_api/internal/domain"
	"myproject_api/internal/storage"
)

type PostgresStorage struct {
	db *pgxpool.Pool
}

func NewPostgresStorage(ctx context.Context, dsn string) (*PostgresStorage, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return &PostgresStorage{db: pool}, nil
}

func (s *PostgresStorage) Create(ctx context.Context, task *domain.Task) error {
	now := time.Now().UTC()
	task.CreatedAt = now
	task.UpdatedAt = now
	if task.Status == "" {
		task.Status = domain.StatusActive
	}
	if task.ID == "" {
		task.ID = generateID()
	}

	const q = `
		INSERT INTO tasks (id, title, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := s.db.Exec(ctx, q,
		task.ID, task.Title, task.Description, task.Status,
		task.CreatedAt, task.UpdatedAt,
	)
	return err
}

func (s *PostgresStorage) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	task := &domain.Task{}

	const q = `
		SELECT id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	err := s.db.QueryRow(ctx, q, id).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status,
		&task.CreatedAt, &task.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (s *PostgresStorage) GetAll(ctx context.Context, statusFilter *domain.TaskStatus) ([]*domain.Task, error) {
	var query = `SELECT id, title, description, status, created_at, updated_at FROM tasks`
	var args []any

	if statusFilter != nil {
		query += ` WHERE status = $1`
		args = append(args, *statusFilter)
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		t := &domain.Task{}
		if err := rows.Scan(
			&t.ID, &t.Title, &t.Description, &t.Status,
			&t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (s *PostgresStorage) Update(ctx context.Context, id string, updates map[string]interface{}) (*domain.Task, error) {
	task, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if v, ok := updates["title"].(string); ok && v != "" {
		task.Title = v
	}
	if v, ok := updates["description"].(string); ok {
		task.Description = v
	}
	if v, ok := updates["status"].(string); ok && (v == "active" || v == "completed") {
		task.Status = domain.TaskStatus(v)
	}
	task.UpdatedAt = time.Now().UTC()

	const q = `
		UPDATE tasks
		SET title = $1, description = $2, status = $3, updated_at = $4
		WHERE id = $5
	`

	_, err = s.db.Exec(ctx, q,
		task.Title, task.Description, task.Status, task.UpdatedAt, id,
	)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *PostgresStorage) Delete(ctx context.Context, id string) error {
	const q = `DELETE FROM tasks WHERE id = $1`
	cmd, err := s.db.Exec(ctx, q, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	return nil
}

func (s *PostgresStorage) Close() {
	if s != nil && s.db != nil {
		s.db.Close()
	}
}

func generateID() string {
	return uuid.New().String()
}
