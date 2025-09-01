package routes

import (
	"example.com/rest-api/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	authenticated := server.Group("/")
	authenticated.Use(middleware.Authenticated)
	authenticated.GET("/events", GetEvents)
	authenticated.GET("/event/:id", GetEvent)
	authenticated.POST("/events", AddEvent)
	authenticated.PUT("/event/:id", UpdateEvent)
	authenticated.DELETE("/event/:id", DeleteEvent)
	authenticated.POST("/user", CreateUser)
	server.POST("/user/login", LoginUser)
}
