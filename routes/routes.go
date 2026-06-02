package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/saurav11sarkar/curd/controller"
	"github.com/saurav11sarkar/curd/middlewares"
)

func SetupRoutes(router *gin.Engine) {
	auth := router.Group("/auth")
	{
		auth.POST("/register", controller.Register)
		auth.POST("/login", controller.Login)
	}
	task := router.Group("/task")
	task.Use(middlewares.AuthMiddleware())
	{
		task.POST("/create", controller.Create)
		task.GET("/", controller.GetTask)
	}

}
