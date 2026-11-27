package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"task-management/internal/domain"
)

// MockTaskRepository replaces the real PostgreSQL repository.
type MockTaskRepository struct {
	createInput domain.Task
	createdTask domain.Task
	createErr   error
	createCalls int

	tasks     []domain.Task
	getAllErr error

	getByID      int64
	task         domain.Task
	getByIDErr   error
	getByIDCalls int

	updateID    int64
	updateInput domain.Task
	updatedTask domain.Task
	updateErr   error

	deleteID    int64
	deleteErr   error
	deleteCalls int
}

// Create implements TaskRepository.
func (m *MockTaskRepository) Create(
	ctx context.Context,
	task domain.Task,
) (domain.Task, error) {
	m.createCalls++
	m.createInput = task
	return m.createdTask, m.createErr
}

// GetAll implements TaskRepository.
func (m *MockTaskRepository) GetAll(
	ctx context.Context,
) ([]domain.Task, error) {
	return m.tasks, m.getAllErr
}

// GetByID implements TaskRepository.
func (m *MockTaskRepository) GetByID(
	ctx context.Context,
	id int64,
) (domain.Task, error) {
	m.getByIDCalls++
	m.getByID = id
	return m.task, m.getByIDErr
}

// Update implements TaskRepository.
func (m *MockTaskRepository) Update(
	ctx context.Context,
	id int64,
	task domain.Task,
) (domain.Task, error) {
	m.updateID = id
	m.updateInput = task
	return m.updatedTask, m.updateErr
}

// Delete implements TaskRepository.
func (m *MockTaskRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	m.deleteCalls++
	m.deleteID = id
	return m.deleteErr
}

func TestCreateTask(t *testing.T) {
	expected := domain.Task{
		ID:    1,
		Title: "Learn Go",
	}

	mockRepo := &MockTaskRepository{
		createdTask: expected,
	}

	service := NewTaskService(mockRepo)

	result, err := service.CreateTask(
		context.Background(),
		domain.Task{Title: "Learn Go"},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != expected.ID {
		t.Errorf("expected ID %d, got %d", expected.ID, result.ID)
	}

	if mockRepo.createCalls != 1 {
		t.Errorf("expected 1 repository call, got %d", mockRepo.createCalls)
	}

	if mockRepo.createInput.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}

	if mockRepo.createInput.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be set")
	}
}

func TestCreateTaskWithoutTitle(t *testing.T) {
	mockRepo := &MockTaskRepository{}
	service := NewTaskService(mockRepo)

	_, err := service.CreateTask(
		context.Background(),
		domain.Task{Title: "   "},
	)

	if err == nil {
		t.Fatal("expected validation error for empty title")
	}

	if mockRepo.createCalls != 0 {
		t.Error("repository should not be called for invalid title")
	}
}

func TestGetAllTasks(t *testing.T) {
	expected := []domain.Task{
		{ID: 1, Title: "Learn Go"},
		{ID: 2, Title: "Learn Echo"},
	}

	mockRepo := &MockTaskRepository{
		tasks: expected,
	}

	service := NewTaskService(mockRepo)

	result, err := service.GetAllTasks(context.Background())

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(result))
	}
}

func TestGetTaskByID(t *testing.T) {
	expected := domain.Task{
		ID:    1,
		Title: "Learn Go",
	}

	mockRepo := &MockTaskRepository{
		task: expected,
	}

	service := NewTaskService(mockRepo)

	result, err := service.GetTaskByID(
		context.Background(),
		1,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != 1 {
		t.Errorf("expected ID 1, got %d", result.ID)
	}

	if mockRepo.getByID != 1 {
		t.Errorf("expected repository ID 1, got %d", mockRepo.getByID)
	}
}

func TestGetTaskByIDInvalidID(t *testing.T) {
	mockRepo := &MockTaskRepository{}
	service := NewTaskService(mockRepo)

	_, err := service.GetTaskByID(
		context.Background(),
		0,
	)

	if err == nil {
		t.Fatal("expected error for invalid ID")
	}

	if mockRepo.getByIDCalls != 0 {
		t.Error("repository should not be called for invalid ID")
	}
}

func TestUpdateTask(t *testing.T) {
	expected := domain.Task{
		ID:    1,
		Title: "Updated Go Task",
	}

	mockRepo := &MockTaskRepository{
		updatedTask: expected,
	}

	service := NewTaskService(mockRepo)

	result, err := service.UpdateTask(
		context.Background(),
		1,
		domain.Task{Title: "Updated Go Task"},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Title != expected.Title {
		t.Errorf("expected title %q, got %q", expected.Title, result.Title)
	}

	if mockRepo.updateID != 1 {
		t.Errorf("expected update ID 1, got %d", mockRepo.updateID)
	}

	if mockRepo.updateInput.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be set")
	}
}

func TestDeleteTask(t *testing.T) {
	mockRepo := &MockTaskRepository{}
	service := NewTaskService(mockRepo)

	err := service.DeleteTask(
		context.Background(),
		1,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if mockRepo.deleteID != 1 {
		t.Errorf("expected delete ID 1, got %d", mockRepo.deleteID)
	}

	if mockRepo.deleteCalls != 1 {
		t.Errorf("expected 1 delete call, got %d", mockRepo.deleteCalls)
	}
}

// Ensure the mock satisfies the outbound port.
var _ interface {
	Create(context.Context, domain.Task) (domain.Task, error)
	GetAll(context.Context) ([]domain.Task, error)
	GetByID(context.Context, int64) (domain.Task, error)
	Update(context.Context, int64, domain.Task) (domain.Task, error)
	Delete(context.Context, int64) error
} = (*MockTaskRepository)(nil)

// Keep imports available for additional error tests.
var _ = errors.New
var _ = time.Now

func TestCreateTaskRepositoryError(t *testing.T) {
	expectedErr := errors.New("database connection failed")

	mockRepo := &MockTaskRepository{
		createErr: expectedErr,
	}

	service := NewTaskService(mockRepo)

	_, err := service.CreateTask(
		context.Background(),
		domain.Task{Title: "Learn Go"},
	)

	if err == nil {
		t.Fatal("expected repository error, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected %v, got %v", expectedErr, err)
	}
}

func TestGetAllTasksRepositoryError(t *testing.T) {
	expectedErr := errors.New("database query failed")

	mockRepo := &MockTaskRepository{
		getAllErr: expectedErr,
	}

	service := NewTaskService(mockRepo)

	_, err := service.GetAllTasks(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected %v, got %v", expectedErr, err)
	}
}

func TestGetTaskByIDRepositoryError(t *testing.T) {
	expectedErr := errors.New("task not found")

	mockRepo := &MockTaskRepository{
		getByIDErr: expectedErr,
	}

	service := NewTaskService(mockRepo)

	_, err := service.GetTaskByID(
		context.Background(),
		100,
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected %v, got %v", expectedErr, err)
	}
}

func TestUpdateTaskRepositoryError(t *testing.T) {
	expectedErr := errors.New("update failed")

	mockRepo := &MockTaskRepository{
		updateErr: expectedErr,
	}

	service := NewTaskService(mockRepo)

	_, err := service.UpdateTask(
		context.Background(),
		1,
		domain.Task{Title: "Updated task"},
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected %v, got %v", expectedErr, err)
	}
}

func TestDeleteTaskRepositoryError(t *testing.T) {
	expectedErr := errors.New("delete failed")

	mockRepo := &MockTaskRepository{
		deleteErr: expectedErr,
	}

	service := NewTaskService(mockRepo)

	err := service.DeleteTask(
		context.Background(),
		1,
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected %v, got %v", expectedErr, err)
	}
}
