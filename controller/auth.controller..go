package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saurav11sarkar/curd/model"
	"github.com/saurav11sarkar/curd/repository"
	"github.com/saurav11sarkar/curd/utils"
)

type authInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Register(c *gin.Context) {
	var input authInput
	if err := c.BindJSON(&input); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	user := model.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
	}
	err := repository.CreateUser(&user)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, "user create successfully", user)
}

func Login(c *gin.Context) {
	var input authInput
	if err := c.BindJSON(&input); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	user, err := repository.GetUserByEmail(input.Email)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	if user.Password != input.Password {
		utils.Error(c, http.StatusUnauthorized, "wrong password")
		return
	}

	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, "token create failed")
		return
	}
	utils.Success(c, http.StatusOK, "token create successfully", gin.H{"token": token,
		"data": user,
	})

}
