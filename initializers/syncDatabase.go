package initializers

import "trim-tgbot/models"

func SyncDatabase() {
	DB.AutoMigrate(&models.Member{})
}
