package main

import (
	"gin-rest-api.devbc/db"
	"gin-rest-api.devbc/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	server.Run("localhost:8080")
}
