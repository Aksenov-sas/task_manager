package main

import (
	"blog_platform/internal/cache"
	"blog_platform/internal/config"
	"blog_platform/internal/handlers"
	"blog_platform/internal/middleware"
	"blog_platform/internal/service"
	"blog_platform/pkg/auth"
	"blog_platform/pkg/database"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Загружаем environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден")
	}

	//Загружаем конфиг
	cfg := config.Load()

	//Подключаемся к БД
	db, err := database.New(cfg)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()
	log.Println("Подключение к БД успешно")

	//Выполняем миграции
	if err := db.AutoMigrate(); err != nil {
		log.Fatal("Ошибка при выполнении миграций:", err)
	}

	//Подключаемся к Redis
	redisClient, err := cache.New(cfg)
	if err != nil {
		log.Fatal("Ошибка подключения к Redis", err)
	}
	defer redisClient.Close()
	log.Println("Подключение к Redis успешно")

	//Инициализируем JWT менеджер
	jwtManager := auth.NewJWTManager(cfg.JWTSecret)

	//Инициализируем сервисы
	authService := service.NewAuthService(db.DB, jwtManager)
	taskSevice := service.NewTaskService(db.DB)

	//Инициализурем хендлеры
	authHAndler := handlers.NewAuthHandler(authService)
	taskHAndler := handlers.NewTaskHandler(taskSevice)

	//Настройка GIN
	if cfg.GIN_MODE == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	//Настройка middleware
	router.Use(middleware.CORS())
	router.Use(gin.Recovery()) //Восстановление после паник

	//Публичные маршруты
	public := router.Group("api/")
	{
		public.POST("/register", authHAndler.Register)
		public.POST("/login", authHAndler.Login)
	}
	//Защита маршрутов(проверка JWT токена)
	protected := router.Group("api/")
	protected.Use(middleware.AuthMiddleware(jwtManager))
	{
		//Auth
		protected.GET("/profile", authHAndler.GetProfile)

		//Tasks
		protected.POST("/tasks", taskHAndler.CreateTask)
		protected.GET("/tasks", taskHAndler.GetTasks)
		protected.GET("/tasks/:id", taskHAndler.GetTask)
		protected.PUT("/tasks/:id", taskHAndler.UpdateTask)
		protected.DELETE("/tasks/:id", taskHAndler.DeleteTask)
		protected.GET("/tasks/status/:status", taskHAndler.GetTasksByStatus)
	}

	//Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "OK",
			"database":  "connected",
			"redis":     "connected",
			"timestamp": gin.H{},
		})
	})

	//Запуск сервера
	log.Printf("Сервер запущен на порту %s", cfg.ServerPort)

	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
