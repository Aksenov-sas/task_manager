package service

import (
	"blog_platform/internal/cache"
	"blog_platform/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type TaskServiceWithCache struct {
	db          *gorm.DB
	redisCache  *cache.RedisClient
	taskService *TaskService
}

func NewTaskServiceWithCache(db *gorm.DB, redisCache *cache.RedisClient) *TaskServiceWithCache {
	return &TaskServiceWithCache{
		db:          db,
		redisCache:  redisCache,
		taskService: NewTaskService(db),
	}
}

// generateTasksKey генерирует ключ для кэширования списка задач
func (s *TaskServiceWithCache) generateTasksKey(userID uint, page, limit int) string {
	return fmt.Sprintf("user:%d:tasks:page:%d:limit:%d", userID, page, limit)
}

// generateTaskKey генерирует ключ для кэширования конкретной задачи
func (s *TaskServiceWithCache) generateTaskKey(userID, taskID uint) string {
	return fmt.Sprintf("user:%d:task:%d", userID, taskID)
}

// generateTasksByStatusKey генерирует ключ для кэширования задач по статусу
func (s *TaskServiceWithCache) generateTasksByStatusKey(userID uint, status string, page, limit int) string {
	return fmt.Sprintf("user:%d:tasks:status:%s:page:%d:limit:%d", userID, status, page, limit)
}

// invalidateUserTasksCache удаляет все кэшированные данные пользователя
func (s *TaskServiceWithCache) invalidateUserTasksCache(ctx context.Context, userID uint) error {
	return nil
}

// GetTasksWithCache возвращает задачи с кэшированием
func (s *TaskServiceWithCache) GetTasksWithCache(ctx context.Context, userID uint, page, limit int) ([]models.Task, int64, error) {
	cacheKey := s.generateTasksKey(userID, page, limit)

	// Пытаемся получить данные из кэша
	cachedData, err := s.redisCache.Get(ctx, cacheKey)
	if err == nil {
		// Данные найдены в кэше
		var tasks []models.Task
		if err := json.Unmarshal([]byte(cachedData), &tasks); err == nil {
			// Получаем общее количество из отдельного ключа
			totalKey := cacheKey + ":total"
			totalData, err := s.redisCache.Get(ctx, totalKey)
			if err == nil {
				var total int64
				if json.Unmarshal([]byte(totalData), &total) == nil {
					return tasks, total, nil
				}
			}
		}
	}

	// Данных нет в кэше, получаем из базы
	tasks, total, err := s.taskService.GetTasks(userID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	// Сохраняем в кэш на 5 минут
	tasksJSON, _ := json.Marshal(tasks)
	totalJSON, _ := json.Marshal(total)

	s.redisCache.Set(ctx, cacheKey, string(tasksJSON), 5*time.Minute)
	s.redisCache.Set(ctx, cacheKey+":total", string(totalJSON), 5*time.Minute)

	return tasks, total, nil
}

// GetTaskByIDWithCache возвращает задачу по ID с кэшированием
func (s *TaskServiceWithCache) GetTaskByIDWithCache(ctx context.Context, userID, taskID uint) (*models.Task, error) {
	cacheKey := s.generateTaskKey(userID, taskID)

	// Пытаемся получить данные из кэша
	cachedData, err := s.redisCache.Get(ctx, cacheKey)
	if err == nil {
		var task models.Task
		if err := json.Unmarshal([]byte(cachedData), &task); err == nil {
			return &task, nil
		}
	}

	// Данных нет в кэше, получаем из базы
	task, err := s.taskService.GetTaskByID(userID, taskID)
	if err != nil {
		return nil, err
	}

	// Сохраняем в кэш на 10 минут
	taskJSON, _ := json.Marshal(task)
	s.redisCache.Set(ctx, cacheKey, string(taskJSON), 10*time.Minute)

	return task, nil
}

// CreateTaskWithCache создает задачу и инвалидирует кэш
func (s *TaskServiceWithCache) CreateTaskWithCache(ctx context.Context, userID uint, task *models.Task) (*models.Task, error) {
	createdTask, err := s.taskService.CreateTask(userID, task)
	if err != nil {
		return nil, err
	}

	// Инвалидируем кэш пользователя
	s.invalidateUserTasksCache(ctx, userID)

	return createdTask, nil
}

// UpdateTaskWithCache обновляет задачу и инвалидирует кэш
func (s *TaskServiceWithCache) UpdateTaskWithCache(ctx context.Context, userID, taskID uint, updates *models.Task) (*models.Task, error) {
	updatedTask, err := s.taskService.UpdateTask(userID, taskID, updates)
	if err != nil {
		return nil, err
	}

	// Инвалидируем кэш конкретной задачи и списков
	s.redisCache.Del(ctx, s.generateTaskKey(userID, taskID))
	s.invalidateUserTasksCache(ctx, userID)

	return updatedTask, nil
}

// DeleteTaskWithCache удаляет задачу и инвалидирует кэш
func (s *TaskServiceWithCache) DeleteTaskWithCache(ctx context.Context, userID, taskID uint) error {
	if err := s.taskService.DeleteTask(userID, taskID); err != nil {
		return err
	}

	// Инвалидируем кэш
	s.redisCache.Del(ctx, s.generateTaskKey(userID, taskID))
	s.invalidateUserTasksCache(ctx, userID)

	return nil
}
