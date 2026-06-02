package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/saurav11sarkar/curd/config"
	"github.com/saurav11sarkar/curd/model"
	"github.com/saurav11sarkar/curd/routes"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	router := gin.Default()
	config.Connect()
	err := config.DB.AutoMigrate(
		&model.User{},
		&model.Task{},
	)
	routes.SetupRoutes(router)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Database migrated")
	fmt.Println("Server is running on port http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
