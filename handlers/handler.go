package handlers

import (
	"net/http"
	"task-manager/initializers"
	"task-manager/models"
	"time"

	"github.com/gin-gonic/gin"
)

func CreateTask(c *gin.Context) {
	var newTask struct {
		UserID      uint       `json:"user_id"`
		Description string     `json:"description"`
		IsCompleted bool       `json:"is_completed"`
		Priority    int        `json:"priority"`
		DueDate     *time.Time `json:"due_date"`
	}

	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, exists := c.Get("user")
	if !exists {
		c.JSON(401, gin.H{
			"error": "unauthorized",
		})
		return
	}
	loggedInUser := user.(models.Users)
	newTask.UserID = loggedInUser.ID

	work := models.Task{
		UserID:      newTask.UserID,
		Description: newTask.Description,
		IsCompleted: newTask.IsCompleted,
		Priority:    newTask.Priority,
		DueDate:     newTask.DueDate}
	result := initializers.DB.Create(&work)
	if result.Error != nil {
		c.JSON(400, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task": work,
	})
}

func ReadAllTask(c *gin.Context) {
	var work []models.Task
	rawUserID, _ := c.Get("user")
	user, ok := rawUserID.(models.Users)
	if !ok {
		c.JSON(401, gin.H{
			"error": "failed to retrieve user from context",
		})
		return
	}
	userID := user.ID
	if err := initializers.DB.Where("user_id = ?", userID).Find(&work).Error; err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task": work,
	})
}

func ReadTask(c *gin.Context) {
	var work models.Task
	id := c.Param("id")
	rawUserID, _ := c.Get("user")
	user, ok := rawUserID.(models.Users)
	if !ok {
		c.JSON(401, gin.H{
			"error": "failed to retrieve user from context",
		})
		return
	}
	userID := user.ID
	if err := initializers.DB.Where("id = ? AND user_ID = ?", id, userID).First(&work).Error; err != nil {
		c.JSON(404, gin.H{"error": "Task not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task": work,
	})
}

func UpdateTask(c *gin.Context) {
	var newTask struct {
		Description string     `json:"description"`
		IsCompleted *bool      `json:"is_completed"`
		Priority    int        `json:"priority"`
		DueDate     *time.Time `json:"due_date"`
	}
	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request payload",
		})
		return
	}

	var work models.Task
	rawUserID, _ := c.Get("user")
	user, ok := rawUserID.(models.Users)
	if !ok {
		c.JSON(401, gin.H{
			"error": "failed to retrieve user from context",
		})
		return
	}
	userID := user.ID
	id := c.Param("id")
	if err := initializers.DB.Where("id = ? AND user_id = ?", id, userID).First(&work).Error; err != nil {
		c.JSON(404, gin.H{"error": "Task not found or unauthorized"})
		return
	}

	updates := models.Task{
		Description: newTask.Description,
		Priority:    newTask.Priority,
		DueDate:     newTask.DueDate}
	if newTask.IsCompleted != nil {
		updates.IsCompleted = *newTask.IsCompleted
	}

	initializers.DB.Model(&work).Updates(updates)
	// Fetch the updated task to return the latest data
	initializers.DB.First(&work, work.ID)

	c.JSON(http.StatusOK, gin.H{
		"task": work,
	})
}

func DeleteTask(c *gin.Context) {
	taskID := c.Param("id")
	rawUserID, _ := c.Get("user")
	userID := rawUserID.(models.Users).ID
	// Delete ONLY IF it belongs to this user
	result := initializers.DB.Where("id = ? AND user_id = ?", taskID, userID).Delete(&models.Task{})

	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Database error",
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Task not found or unauthorized"})
		return
	}

	c.JSON(200, gin.H{"message": "Deleted successfully"})
}
