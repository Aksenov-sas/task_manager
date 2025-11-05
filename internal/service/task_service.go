package service

import (
	"blog_platform/internal/models"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrAccessDenied = errors.New("access denied")
)

type TaskService struct {
	db *gorm.DB
}

func NewTaskService(db *gorm.DB) *TaskService {
	return &TaskService{
		db: db,
	}
}

// CreateTask создает новую задачу для пользователя
func (s *TaskService) CreateTask(UserID uint, task *models.Task) (*models.Task, error) {
	task.UserID = UserID

	if err := s.db.Create(task).Error; err != nil {
		return nil, err
	}
	return task, nil
}

// GetTasks возвращает все задачи пользователя с пагинацией
func (s *TaskService) GetTasks(UserID uint, page, limit int) ([]models.Task, int64, error) {
	var tasks []models.Task
	var total int64

	//Считаем общее кол-во задач пользователя
	if err := s.db.Model(&models.Task{}).Where("user_id = ?", UserID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	//Получаем задачи с пагинацией
	offset := (page - 1) * limit
	if err := s.db.Where("user_id = ?", UserID).Order("created_at DESC").Offset(offset).Limit(limit).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}
	return tasks, total, nil
}

// GetTaskByID возвращает задачу по ID (только если она принадлежит пользователю)
func (s *TaskService) GetTaskByID(UserID, taskID uint) (*models.Task, error) {
	var task models.Task
	if err := s.db.Where("id = ? AND user_id", taskID, UserID).First(&task).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return &task, nil
}

// UpdateTask обновляет задачу пользователя
func (s *TaskService) UpdateTask(UserID, taskID uint, updates *models.Task) (*models.Task, error) {
	// Сначала проверяем, что задача существует и принадлежит пользователю
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", taskID, UserID).First(&task).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	// Обновляем только разрешенные поля
	if err := s.db.Model(&task).Updates(map[string]interface{}{
		"title":       updates.Title,
		"description": updates.Description,
		"status":      updates.Status,
		"priority":    updates.Priority,
		"due_date":    updates.DueDate,
	}).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

// DeleteTask удаляет задачу пользователя
func (s *TaskService) DeleteTask(UserID, taskID uint) error {
	// Проверяем, что задача существует и принадлежит пользователю
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", taskID, UserID).First(&task).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTaskNotFound
		}
		return err
	}
	return s.db.Delete(&task).Error
}

// GetTasksByStatus возвращает задачи по статусу
func (s *TaskService) GetTasksByStatus(UserID uint, status string, page, limit int) ([]models.Task, int64, error) {
	var tasks []models.Task
	var total int64

	// Считаем общее количество задач по статусу
	if err := s.db.Model(&models.Task{}).Where("status = ? AND user_id = ?", status, UserID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Получаем задачи с пагинацией
	offset := (page - 1) * limit
	if err := s.db.Where("status = ? AND user_id = ?", status, UserID).Order("created_at DESC").Offset(offset).Limit(limit).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}
