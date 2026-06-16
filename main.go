package main

import (
	"task-manager/authentication"
	"task-manager/authorization"
	"task-manager/handlers"
	"task-manager/initializers"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariable()
	initializers.Database()
	initializers.SyncDb()
}

func main() {
	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// CORS middleware allow all origins and Authorization headers for development
	corsConfig := cors.Config{
		AllowOrigins: []string{"http://localhost:8080"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}
	r.Use(cors.New(corsConfig))

	// protected(private) route (authentication needed)
	protected := r.Group("/tasks")
	protected.Use(authorization.RequireAuth)
	// Define the endpoints and their corresponding handler functions
	protected.POST("/create", handlers.CreateTask)
	protected.GET("/readAll", handlers.ReadAllTask)
	protected.GET("/read/:id", handlers.ReadTask)
	protected.PUT("/update/:id", handlers.UpdateTask)
	protected.DELETE("/delete/:id", handlers.DeleteTask)

	// public route(no authentication needed)
	r.POST("/signup", authentication.Signup)
	r.POST("/login", authentication.Login)
	r.GET("/validate", authorization.RequireAuth, authentication.Validate)
	r.Run()
}
