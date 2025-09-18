package utils

import (
	"errors"
	"log"
	"time"
	"trim-tgbot/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gorm.io/gorm"
)

func AddOrUpdateMemberOnJoin(db *gorm.DB, chatID int64, user tgbotapi.User, days int) error {
	// compute removal midnight after given days
	removeAt := time.Now().AddDate(0, 0, days)
	removeAt = time.Date(removeAt.Year(), removeAt.Month(), removeAt.Day(), 0, 0, 0, 0, removeAt.Location())

	var m models.Member
	err := db.Where("telegram_id = ? AND group_id = ? ", user.ID, chatID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// create new membership
		m = models.Member{
			TelegramID: user.ID,
			Username:   user.UserName,
			GroupID:    chatID,
			RemoveAt:   removeAt,
		}
		if err := db.Create(&m).Error; err != nil {
			return err
		}
		log.Printf("Created membership: user=%d removeAt=%v", user.ID, chatID, removeAt)
		return nil
	}
	if err != nil {
		return err
	}

	// record exists
	if m.IsRemoved != false {
		newM := models.Member{
			TelegramID: user.ID,
			Username:   user.UserName,
			GroupID:    chatID,
			RemoveAt:   removeAt,
		}
		if err := db.Create(&newM).Error; err != nil {
			return err
		}
		log.Printf("Recreated membership for previously removed user: user=%d group=%d removeAt=%v", user.ID, chatID, removeAt)
		return nil
	}

	// active membership => update removeAt
	m.Username = user.UserName
	m.RemoveAt = removeAt
	if err := db.Save(&m).Error; err != nil {
		return err
	}
	log.Printf("Updated membership: user=%d group=%d newRemoveAt=%v", user.ID, chatID, removeAt)
	return nil
}
