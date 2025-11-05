package middleware

import (
	"blog_platform/pkg/auth"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware проверяет JWT токен и добавляет userID в контекст
func AuthMiddleware(jwtManager *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		//Получаем заголовок
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Заголовок авторизации пуст",
			})
			c.Abort()
			return
		}
		// Проверяем формат: "Bearer {token}"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Неподходящий формат токена",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		//Проверка токена
		claims, err := jwtManager.VerifyToken(tokenString)
		if err != nil {
			switch err {
			case auth.ErrExpiredToken:
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "Токен просрочен",
				})
			case auth.ErrInvalidToken:
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "Неправильный токен",
				})
			default:
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "Неправильный токен",
				})
			}
			c.Abort()
			return
		}
		c.Set("username", claims.Username)
		c.Set("userID", claims.Id)
		c.Set("userEmail", claims.Email)

		c.Next()
	}
}
