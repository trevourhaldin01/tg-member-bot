package jobs

import (
	"log"
	"time"
	"trim-tgbot/initializers"
	"trim-tgbot/models"
	"trim-tgbot/telegram"
	"trim-tgbot/utils"
)

func StartDailyRemovalJob() {
	go func() {
		for {
			now := time.Now()
			// schedule next midnight
			nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
			sleepDuration := nextMidnight.Sub(now)

			log.Printf("Daily removal job sleeping until %v", nextMidnight)
			time.Sleep(sleepDuration)
			removeExpiredMembers()

		}
	}()
}

func removeExpiredMembers() {
	log.Println("Running daily removal job....")

	var members []models.Member
	if err := initializers.DB.Where("remove_at <= ? AND is_removed = ?", time.Now(), false).Find(&members).Error; err != nil {
		log.Printf("Error querying expired members: %v", err)
		return
	}

	for _, m := range members {
		err := utils.Retry(3, 5*time.Second, func() error {
			return telegram.BanChatMember(m.GroupID, m.TelegramID)
		})
		if err != nil {
			log.Printf("Failed to remove %d from group %d: %v", m.TelegramID, m.GroupID, err)
			continue
		}

		// mark as removed in DB
		// now := time.Now()
		initializers.DB.Model(&m).Update("is_removed", true)
	}

}
