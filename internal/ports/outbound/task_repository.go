package outbound

import (
	"context"

	"task-management/internal/domain"
)

type TaskRepository interface {
	Create(ctx context.Context, task domain.Task) (domain.Task, error)

	GetAll(ctx context.Context) ([]domain.Task, error)

	GetByID(ctx context.Context, id int64) (domain.Task, error)

	Update(ctx context.Context, id int64, task domain.Task) (domain.Task, error)

	Delete(ctx context.Context, id int64) error
}
