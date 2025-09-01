package middleware

import (
	"example.com/rest-api/utilites"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Authenticated(context *gin.Context) {
	authHeader := context.GetHeader("Authorization")
	if authHeader == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Authorization header is empty"})
		return
	}
	userId, err := utilites.VerifyToken(authHeader)
	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}
	context.Set("userId", userId)
}
