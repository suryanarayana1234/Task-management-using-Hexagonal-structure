package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"task-management/internal/domain"
	"task-management/internal/ports/outbound"
)

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) outbound.TaskRepository {
	return &TaskRepository{
		db: db,
	}
}

// Create inserts a new task into PostgreSQL.
func (r *TaskRepository) Create(ctx context.Context, task domain.Task) (domain.Task, error) {

	query := `
        INSERT INTO tasks (title, description, completed, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, title, description, completed, created_at, updated_at
    `

	err := r.db.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Completed,
		task.CreatedAt,
		task.UpdatedAt,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		return domain.Task{}, fmt.Errorf("create task: %w", err)
	}

	return task, nil
}

// GetAll retrieves all tasks.
func (r *TaskRepository) GetAll(ctx context.Context) ([]domain.Task, error) {

	query := `
        SELECT id, title, description, completed, created_at, updated_at
        FROM tasks
        ORDER BY id
    `

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get all tasks: %w", err)
	}

	defer rows.Close()

	tasks := make([]domain.Task, 0)

	for rows.Next() {

		var task domain.Task

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Completed,
			&task.CreatedAt,
			&task.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

	return tasks, nil
}

// GetByID retrieves a task using its ID.
func (r *TaskRepository) GetByID(ctx context.Context, id int64) (domain.Task, error) {

	query := `
        SELECT id, title, description, completed, created_at, updated_at
        FROM tasks
        WHERE id = $1
    `

	var task domain.Task

	err := r.db.QueryRow(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, fmt.Errorf("task with ID %d not found", id)
	}

	if err != nil {
		return domain.Task{}, fmt.Errorf("get task by ID: %w", err)
	}

	return task, nil
}

// Update modifies an existing task.
func (r *TaskRepository) Update(ctx context.Context, id int64, task domain.Task) (domain.Task, error) {

	query := `
        UPDATE tasks
        SET title = $1,
            description = $2,
            completed = $3,
            updated_at = $4
        WHERE id = $5
        RETURNING id, title, description, completed, created_at, updated_at
    `

	err := r.db.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Completed,
		task.UpdatedAt,
		id,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Task{}, fmt.Errorf("task with ID %d not found", id)
	}

	if err != nil {
		return domain.Task{}, fmt.Errorf("update task: %w", err)
	}

	return task, nil
}

// Delete removes a task.
func (r *TaskRepository) Delete(ctx context.Context, id int64) error {

	query := `
        DELETE FROM tasks
        WHERE id = $1
    `

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("task with ID %d not found", id)
	}

	return nil
}

// Compile-time verification of the outbound port implementation.
var _ outbound.TaskRepository = (*TaskRepository)(nil)
