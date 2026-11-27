package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"task-management/internal/domain"
	"task-management/internal/ports/inbound"
	"task-management/internal/ports/outbound"
)

type TaskService struct {
	repository outbound.TaskRepository
}

func NewTaskService(repository outbound.TaskRepository) inbound.TaskUseCase {
	return &TaskService{
		repository: repository,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, task domain.Task) (domain.Task, error) {

	if strings.TrimSpace(task.Title) == "" {
		return domain.Task{}, errors.New("task title is required")
	}

	task.CreatedAt = time.Now()
	task.UpdatedAt = task.CreatedAt

	return s.repository.Create(ctx, task)
}

func (s *TaskService) GetAllTasks(ctx context.Context) ([]domain.Task, error) {
	return s.repository.GetAll(ctx)
}

func (s *TaskService) GetTaskByID(ctx context.Context, id int64) (domain.Task, error) {

	if id <= 0 {
		return domain.Task{}, errors.New("invalid task ID")
	}

	return s.repository.GetByID(ctx, id)
}

func (s *TaskService) UpdateTask(ctx context.Context, id int64, task domain.Task) (domain.Task, error) {

	if id <= 0 {
		return domain.Task{}, errors.New("invalid task ID")
	}

	if strings.TrimSpace(task.Title) == "" {
		return domain.Task{}, errors.New("task title is required")
	}

	task.UpdatedAt = time.Now()

	return s.repository.Update(ctx, id, task)
}

func (s *TaskService) DeleteTask(ctx context.Context, id int64) error {

	if id <= 0 {
		return errors.New("invalid task ID")
	}

	return s.repository.Delete(ctx, id)
}
