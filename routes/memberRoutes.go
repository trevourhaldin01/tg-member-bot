package routes

import (
	"trim-tgbot/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterMemberRoutes(rg *gin.RouterGroup) {
	members := rg.Group("/members")
	{
		members.GET("/", controllers.ListMembers)
		members.POST("/", controllers.AddMember)
		// members.POST("/telegram/webhook",controllers.TelegramWebhook)
	}
}
