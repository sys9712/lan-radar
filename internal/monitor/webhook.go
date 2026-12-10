package monitor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// SendWebhook dispatches an alert notification to Discord, Slack, or a generic JSON webhook URL.
func SendWebhook(webhookURL, title, message, details string) error {
	u := strings.TrimSpace(webhookURL)
	if u == "" {
		return nil
	}
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return fmt.Errorf("Webhook URL 必須以 http:// 或 https:// 開頭")
	}

	lower := strings.ToLower(u)
	var payload interface{}

	switch {
	case strings.Contains(lower, "discord.com/api/webhooks/") || strings.Contains(lower, "discordapp.com/api/webhooks/"):
		text := fmt.Sprintf("**[LAN Radar] %s**\n%s", title, message)
		if details != "" {
			text += "\n`" + details + "`"
		}
		payload = map[string]string{"content": text}

	case strings.Contains(lower, "hooks.slack.com/"):
		text := fmt.Sprintf("*[LAN Radar] %s*\n%s", title, message)
		if details != "" {
			text += "\n" + details
		}
		payload = map[string]string{"text": text}

	default:
		payload = map[string]interface{}{
			"app":       "LANRadar",
			"title":     title,
			"message":   message,
			"details":   details,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 6 * time.Second}
	req, err := http.NewRequest(http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "LANRadar/3.0")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("發送 Webhook 失敗: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Webhook 回傳錯誤狀態碼: HTTP %d", resp.StatusCode)
	}
	return nil
}
