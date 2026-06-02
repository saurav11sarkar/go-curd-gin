package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saurav11sarkar/curd/model"
	"github.com/saurav11sarkar/curd/repository"
	"github.com/saurav11sarkar/curd/utils"
)

func Create(c *gin.Context) {
	userID := c.GetUint("user_id")

	var task model.Task
	if err := c.BindJSON(&task); err != nil {
		utils.Error(c, http.StatusUnprocessableEntity, "invalid task")
		return
	}

	task.UserId = userID
	if err := repository.CreateTask(&task); err != nil {
		utils.Error(c, http.StatusUnprocessableEntity, "create task failed")
		return
	}
	utils.Success(c, http.StatusOK, "create task successfully", task)
}

func GetTask(c *gin.Context) {
	userID := c.GetUint("user_id")
	tasks, err := repository.GetTaskByUserID(userID)
	if err != nil {
		utils.Error(c, http.StatusUnprocessableEntity, "get task failed")
		return
	}
	utils.Success(c, http.StatusOK, "get task successfully", tasks)
}
