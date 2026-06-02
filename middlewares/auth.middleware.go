package middlewares

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	jwt2 "github.com/golang-jwt/jwt/v5"
	"github.com/saurav11sarkar/curd/utils"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")

		secret := os.Getenv("JWT_SECRET")

		token, err := jwt2.Parse(tokenString, func(token *jwt2.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err != nil {
			utils.Error(c, http.StatusBadGateway, "Token Error")
			c.Abort()
			return
		}

		claims := token.Claims.(jwt2.MapClaims)
		c.Set("user_id", uint(claims["user_id"].(float64)))
		c.Next()
	}
}
