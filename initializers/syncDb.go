package initializers

import "task-manager/models"

func SyncDb() {
	DB.AutoMigrate(&models.Task{})
	DB.AutoMigrate(&models.Users{})
}
