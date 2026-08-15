package initializers

import "task-manager/models"

func SyncDb() error {
	if err := DB.AutoMigrate(&models.Users{}); err != nil {
		return err
	}
	if err := DB.AutoMigrate(&models.Task{}); err != nil {
		return err
	}
	return nil
}
