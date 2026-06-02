package repository

import (
	"github.com/saurav11sarkar/curd/config"
	"github.com/saurav11sarkar/curd/model"
)

func CreateTask(task *model.Task) error {
	result := config.DB.Create(&task)
	return result.Error
}

func GetTaskByUserID(userID uint) ([]model.Task, error) {
	var tasks []model.Task
	err := config.DB.Where("user_id = ?", userID).Find(&tasks).Error
	return tasks, err
}
