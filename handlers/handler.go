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
		Description string     `json:"description"`
		IsCompleted bool       `json:"is_completed"`
		Priority    int        `json:"priority"`
		DueDate     *time.Time `json:"due_date"`
		UserID      uint       `json:"user_id"`
	}

	c.ShouldBindJSON(&newTask)

	work := models.Task{
		Description: newTask.Description,
		IsCompleted: newTask.IsCompleted,
		Priority:    newTask.Priority,
		DueDate:     newTask.DueDate,
		UserID:      newTask.UserID}
	result := initializers.DB.Create(&work)
	if result.Error != nil {
		c.JSON(400, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	// return the created task as JSON
	c.JSON(http.StatusOK, gin.H{
		"task": work,
	})
}

func ReadAllTask(c *gin.Context) {
	rawUserID, _ := c.Get("userID")
	UserID := uint(rawUserID.(float64))
	var work []models.Task
	if err := initializers.DB.Where("user_id = ?", UserID).Find(&work).Error; err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"task": work,
	})
}

func ReadTask(c *gin.Context) {
	var work models.Task
	id := c.Param("id")
	initializers.DB.First(&work, id)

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
		UserID      uint       `json:"user_id"`
	}
	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request payload",
		})
		return
	}

	var work models.Task
	rawUserID, _ := c.Get("userID")
	userID := uint(rawUserID.(float64))
	id := c.Param("id")
	if err := initializers.DB.Where("id = ? AND user_id = ?", id, userID).First(&work).Error; err != nil {
		c.JSON(404, gin.H{"error": "Task not found or unauthorized"})
		return
	}

	updates := models.Task{
		Description: newTask.Description,
		Priority:    newTask.Priority,
		DueDate:     newTask.DueDate,
		UserID:      newTask.UserID}
	if newTask.IsCompleted != nil {
		updates.IsCompleted = *newTask.IsCompleted
	}

	initializers.DB.Model(&work).Updates(updates)

	c.JSON(http.StatusOK, gin.H{
		"task": work,
	})
}

func DeleteTask(c *gin.Context) {
	rawUserID, _ := c.Get("userID")
	userID := uint(rawUserID.(float64))
	taskID := c.Param("id")

	// Delete ONLY IF it belongs to this user
	result := initializers.DB.Where("id = ? AND user_id = ?", taskID, userID).Delete(&models.Task{})

	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Task not found or unauthorized"})
		return
	}

	c.JSON(200, gin.H{"message": "Deleted successfully"})
}
