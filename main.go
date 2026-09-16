package main

import (
	"log"
	"task-manager/authentication"
	"task-manager/authorization"
	"task-manager/handlers"
	"task-manager/initializers"
	"task-manager/rate"
	"time"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariable()
	initializers.Database()
	if err := initializers.SyncDb(); err != nil {
		log.Printf("database migration failed: %v", err)
	}
}

func main() {
	r := gin.Default()

	// CORS middleware allow all origins and Authorization headers for development
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://127.0.0.1:5501"}, // Must match your frontend's address exactly!
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	limiter := rate.NewRateLimiter(60, time.Minute)
	r.Use(limiter.LimitMiddleWare())
	loginLimiter := rate.NewRateLimiter(5, time.Minute)

	// Define the endpoints and their corresponding handler functions
	// public routes
	r.POST("/signup", authentication.Signup)
	r.POST("/login", loginLimiter.LimitMiddleWareWithMessage("Too many login attempts. Please wait a minute and try again."), authentication.Login)
	r.GET("/validate", authorization.RequireAuth, authentication.Validate)

	// protected routes
	protected := r.Group("/tasks")
	protected.Use(authorization.RequireAuth)
	{
		protected.POST("/create", handlers.CreateTask)
		protected.GET("/readAll", handlers.ReadAllTask)
		protected.GET("/read/:id", handlers.ReadTask)
		protected.PUT("/update/:id", handlers.UpdateTask)
		protected.DELETE("/delete/:id", handlers.DeleteTask)
	}

	r.Run()
}
