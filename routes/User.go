package routes

import (
	"example.com/rest-api/Models"
	"example.com/rest-api/utilites"
	"github.com/gin-gonic/gin"
	"net/http"
)

func CreateUser(context *gin.Context) {
	var user Models.User
	context.Bind(&user)
	err := user.Create()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
	}
	context.JSON(http.StatusCreated, user)
}

func LoginUser(context *gin.Context) {
	var user Models.UserLogin
	context.ShouldBindJSON(&user)
	err := user.Login()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
	}
	jwt, err := utilites.GenerateJwt(user.Email, user.ID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
	}
	context.JSON(http.StatusOK, gin.H{"jwt": jwt, "message": "User Login Successfully"})
}
