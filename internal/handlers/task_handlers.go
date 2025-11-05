package handlers

import (
	"blog_platform/internal/models"
	"blog_platform/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// CreateTask создает новую задачу
func (h *TaskHandler) CreateTask(c *gin.Context) {
	userId := c.GetUint("user_id")

	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Неисправные входные данные",
			"details": err.Error(),
		})
		return
	}

	createdTask, err := h.taskService.CreateTask(userId, &task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка создание задачи",
		})
		return
	}
	c.JSON(http.StatusCreated, createdTask)
}

// GetTasks возвращает список задач пользователя
func (h *TaskHandler) GetTasks(c *gin.Context) {
	userId := c.GetUint("user_id")

	//Параметры пагинации
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit > 1 || limit > 100 {
		limit = 10
	}

	tasks, total, err := h.taskService.GetTasks(userId, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка получения задач",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"tasks": tasks,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

// GetTask возвращает задачу по ID
func (h *TaskHandler) GetTask(c *gin.Context) {
	userId := c.GetUint("user_id")
	taskId, err := strconv.ParseUint(c.Param("id"), 10, 32)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неправильный ID задачи",
		})
		return
	}
	task, err := h.taskService.GetTaskByID(userId, uint(taskId))
	if err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Задача не найдена",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка при получении задачи",
		})
		return
	}
	c.JSON(http.StatusOK, task)
}

// UpdateTask обновляет задачу
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	userID := c.GetUint("userID")
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неправильный ID задачи",
		})
		return
	}

	var updates models.Task
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Неправильные входные данные",
			"details": err.Error(),
		})
		return
	}

	updatedTask, err := h.taskService.UpdateTask(userID, uint(taskID), &updates)
	if err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Задача не найдена",
			})
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка обновления задачи",
		})
		return
	}
	c.JSON(http.StatusOK, updatedTask)
}

// DeleteTask удаляет задачу
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	userId := c.GetUint("user_id")
	taskId, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Неправильный ID задачи",
		})
		return
	}

	if err := h.taskService.DeleteTask(userId, uint(taskId)); err != nil {
		if err == service.ErrTaskNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Задача не найдена",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка при удалении задачи",
		})
		return
	}
	c.Status(http.StatusNoContent)
}

// GetTasksByStatus возвращает задачи по статусу
func (h *TaskHandler) GetTasksByStatus(c *gin.Context) {
	userId := c.GetUint("user_id")
	status := c.Param("status")

	//Валидация статуса
	validStatuses := map[string]bool{
		"pending":     true,
		"in_progress": true,
		"completed":   true,
	}

	if !validStatuses[status] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Недопустимый статус задания",
		})
		return
	}

	//Параметры пагинации
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit > 10 || limit > 100 {
		limit = 10
	}
	tasks, total, err := h.taskService.GetTasksByStatus(userId, status, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Ошибка при получении задач",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"tasks": tasks,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
		"status": status,
	})
}

// GetTasksCached возвращает задачи с кэшированием
func (h *TaskHandler) GetTasksCached(c *gin.Context) {
	userID := c.GetUint("userID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	tasks, total, err := h.taskService.GetTasks(userID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get tasks",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tasks": tasks,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
		"cached": false, // В реальном приложении здесь будет true/false
	})
}
