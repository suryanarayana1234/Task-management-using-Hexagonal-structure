package http

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"task-management/internal/domain"
	"task-management/internal/ports/inbound"
)

type TaskHandler struct {
	useCase inbound.TaskUseCase
}

func NewTaskHandler(useCase inbound.TaskUseCase) *TaskHandler {
	return &TaskHandler{
		useCase: useCase,
	}
}

// CreateTask handles POST /tasks
func (h *TaskHandler) CreateTask(c echo.Context) error {

	var task domain.Task

	if err := c.Bind(&task); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	createdTask, err := h.useCase.CreateTask(
		c.Request().Context(),
		task,
	)

	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, createdTask)
}

// GetAllTasks handles GET /tasks
func (h *TaskHandler) GetAllTasks(c echo.Context) error {

	tasks, err := h.useCase.GetAllTasks(
		c.Request().Context(),
	)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to retrieve tasks",
		})
	}

	return c.JSON(http.StatusOK, tasks)
}

// GetTaskByID handles GET /tasks/:id
func (h *TaskHandler) GetTaskByID(c echo.Context) error {

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid task ID",
		})
	}

	task, err := h.useCase.GetTaskByID(
		c.Request().Context(),
		id,
	)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to retrieve task",
		})
	}

	return c.JSON(http.StatusOK, task)
}

// UpdateTask handles PUT /tasks/:id
func (h *TaskHandler) UpdateTask(c echo.Context) error {

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid task ID",
		})
	}

	var task domain.Task

	if err := c.Bind(&task); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	updatedTask, err := h.useCase.UpdateTask(
		c.Request().Context(),
		id,
		task,
	)

	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, updatedTask)
}

// DeleteTask handles DELETE /tasks/:id
func (h *TaskHandler) DeleteTask(c echo.Context) error {

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid task ID",
		})
	}

	err = h.useCase.DeleteTask(
		c.Request().Context(),
		id,
	)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to delete task",
		})
	}

	return c.NoContent(http.StatusNoContent)
}

// RegisterTaskRoutes registers all task endpoints.
func RegisterTaskRoutes(e *echo.Echo, handler *TaskHandler) {

	e.POST("/tasks", handler.CreateTask)
	e.GET("/tasks", handler.GetAllTasks)
	e.GET("/tasks/:id", handler.GetTaskByID)
	e.PUT("/tasks/:id", handler.UpdateTask)
	e.DELETE("/tasks/:id", handler.DeleteTask)
}
