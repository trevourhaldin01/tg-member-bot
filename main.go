package main

import (
	"time"
	"trim-tgbot/controllers"
	"trim-tgbot/initializers"
	"trim-tgbot/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectDB()
	initializers.SyncDatabase()
}

func main() {
	r := gin.Default()
	r.RedirectTrailingSlash = false
	r.Use(cors.New(cors.Config{
		// AllowOrigins:     []string{"*"}, // <-- Your frontend URL http://localhost:5173
		AllowOriginFunc: func(origin string) bool {
			return true // ✅ Accept all origins
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.POST("/telegram/webhook", controllers.TelegramWebhook)
	api := r.Group("/api/v1")
	{
		routes.RegisterMemberRoutes(api)
	}

	r.Run()

}
