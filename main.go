package main

import (
	"github.com/gin-gonic/gin"

	"task-management-api/handlers"
	"task-management-api/middleware"
)

func main() {

	// Create Gin router
	r := gin.New()
	r.SetTrustedProxies(nil)

	// Register middleware
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger())

	// Create API route group
	api := r.Group("/api/v1")
	{
		api.GET("/tasks", handlers.GetTasks)
		api.GET("/tasks/:id", handlers.GetTask)
		api.POST("/tasks", handlers.CreateTask)
		api.PUT("/tasks/:id", handlers.UpdateTask)
		api.DELETE("/tasks/:id", handlers.DeleteTask)
	}

	// Start server
	r.Run(":8080")
}
