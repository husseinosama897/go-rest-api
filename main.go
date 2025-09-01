package main

import (
	"example.com/rest-api/DB"
	"example.com/rest-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	DB.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)
	err := server.Run(":8080")
	if err != nil {
		return
	}
}
