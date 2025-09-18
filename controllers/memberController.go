package controllers

import (
	"io"
	"log"
	"net/http"
	"time"
	"trim-tgbot/initializers"
	"trim-tgbot/models"
	"trim-tgbot/utils"

	"github.com/gin-gonic/gin"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func AddMember(c *gin.Context) {
	var body struct {
		TelegramID int64  `json:"telegram_id"`
		Username   string `json:"username"`
		GroupID    int64  `json:"group_id"`
		Duration   int    `json:"duration"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	removeAt := time.Now().AddDate(0, 0, body.Duration)

	member := models.Member{
		TelegramID: body.TelegramID,
		Username:   body.Username,
		GroupID:    body.GroupID,
		RemoveAt:   removeAt,
	}

	result := initializers.DB.Create(&member)
	if result.Error != nil {
		c.Status(400)
		return
	}
	c.JSON(http.StatusOK, gin.H{"member": member})
}

func ListMembers(c *gin.Context) {
	var members []models.Member
	initializers.DB.Find(&members)
	c.JSON(http.StatusOK, gin.H{"data": members})
}

func TelegramWebhook(c *gin.Context) {
	body, _ := io.ReadAll(c.Request.Body)
	log.Println("Raw update body:", string(body))

	var upd tgbotapi.Update
	if err := c.ShouldBindJSON(&upd); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid update"})
		return
	}

	const defaultDays = 1

	if upd.Message != nil && upd.Message.NewChatMembers != nil {
		for _, nm := range *&upd.Message.NewChatMembers {
			if err := utils.AddOrUpdateMemberOnJoin(initializers.DB, upd.Message.Chat.ID, nm, defaultDays); err != nil {
				log.Printf("handler error:%v", err)
			}
		}
	}
	c.Status(http.StatusOK)
}
