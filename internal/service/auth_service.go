package service

import (
	"blog_platform/internal/models"
	"blog_platform/pkg/auth"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrUserNotFound       = errors.New("user not found")
)

type AuthService struct {
	db         *gorm.DB
	jwtManager *auth.JWTManager
}

func NewAuthService(db *gorm.DB, jwtManager *auth.JWTManager) *AuthService {
	return &AuthService{
		db:         db,
		jwtManager: jwtManager,
	}
}
func (s *AuthService) Register(req *models.RegisterRequest) (*models.AuthResponse, error) {
	var existingUser models.User
	if err := s.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return nil, ErrEmailAlreadyExists
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
	}
	if err := s.db.Create(user).Error; err != nil {
		return nil, err
	}

	token, err := s.jwtManager.GenerateToken(user)
	if err != nil {
		return nil, err
	}
	response := &models.AuthResponse{Token: token}
	response.User.Username = user.Username
	response.User.Email = user.Email
	response.User.ID = user.ID
	return response, nil
}

// Login выполняет аутентификацию пользователя
func (s *AuthService) Login(req *models.LoginRequest) (*models.AuthResponse, error) {
	var user models.User
	if err := s.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	//Проверяем пароль
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	//Генерируем токен
	token, err := s.jwtManager.GenerateToken(&user)
	if err != nil {
		return nil, err
	}

	//Формируем ответ
	response := &models.AuthResponse{Token: token}
	response.User.Username = user.Username
	response.User.Email = user.Email
	response.User.ID = user.ID

	return response, nil
}

func (s *AuthService) GetUserById(UserId uint) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, UserId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}
