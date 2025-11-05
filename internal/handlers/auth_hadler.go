package handlers

import (
	"blog_platform/internal/models"
	"blog_platform/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register обрабатывает запрос на регистрацию
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest

	//Валидация входных данных
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверные входные данные",
			"details": err.Error(),
		})
		return
	}

	//Вызов сервиса для регистрации
	response, err := h.authService.Register(&req)
	if err != nil {
		switch err {
		case service.ErrEmailAlreadyExists:
			c.JSON(http.StatusConflict, gin.H{"error": "Почта уже используется"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка сервера"})
		}
		return
	}
	c.JSON(http.StatusCreated, response)
}

// Login обрабатывает запрос на вход
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	//Валидация входных данных
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Неправильные введеные данные",
			"details": err.Error()})
		return
	}

	//Вызов сервиса для аутентификации
	response, err := h.authService.Login(&req)
	if err != nil {
		switch err {
		case service.ErrInvalidCredentials:
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Неправильная почта или пароль",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Ошибка на сервере",
			})
		}
		return
	}
	c.JSON(http.StatusOK, response)
}

// GetProfile возвращает профиль текущего пользователя
func (h *AuthHandler) GetProfile(c *gin.Context) {
	UserId, exists := c.Get("UserId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User не авторизован",
		})
		return
	}

	//Получаем информацию о пользователе из БД
	user, err := h.authService.GetUserById(UserId.(uint))
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Пользователь не найден",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Ошибка на севрере",
			})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user":     user,
		"email":    user.Email,
		"username": user.Username,
	})
}
