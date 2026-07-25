package main

import (
	"github.com/gin-gonic/gin"

	"github.com/swarnim98p-afk/school-admission-api/handlers"
)

func main() {

	// Create Gin router
	router := gin.Default()

	// Student Routes
	router.POST("/students", handlers.CreateStudent)
	router.GET("/students", handlers.GetStudents)

	// Start server
	router.Run(":8080")
}