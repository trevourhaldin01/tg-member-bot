package telegram

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
)

func BanChatMember(chatID, userID int64) error {
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/banChatMember", botToken)

	data := url.Values{}
	data.Set("chat_id", fmt.Sprintf("%d", chatID))
	data.Set("user_id", fmt.Sprintf("%d", userID))

	resp, err := http.PostForm(apiURL, data)
	if err != nil {
		return fmt.Errorf("Telegram request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram API error: %s", resp.Status)
	}

	return nil
}
