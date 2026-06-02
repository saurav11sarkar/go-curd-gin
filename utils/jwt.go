package utils

import (
	"os"
	"time"

	jwt2 "github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userId uint) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	claims := jwt2.MapClaims{
		"user_id": userId,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt2.NewWithClaims(jwt2.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
