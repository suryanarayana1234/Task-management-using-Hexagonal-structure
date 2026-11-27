package inbound

import (
	"context"

	"task-management/internal/domain"
)

type TaskUseCase interface {
	CreateTask(ctx context.Context, task domain.Task) (domain.Task, error)

	GetAllTasks(ctx context.Context) ([]domain.Task, error)

	GetTaskByID(ctx context.Context, id int64) (domain.Task, error)

	UpdateTask(ctx context.Context, id int64, task domain.Task) (domain.Task, error)

	DeleteTask(ctx context.Context, id int64) error
}
