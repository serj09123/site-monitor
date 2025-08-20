package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Notifier interface {
	Notify(ctx context.Context, title, message string) error
}

type Telegram struct {
	token   string
	chatID  string
	client  *http.Client
	baseURL string
}

func NewTelegram(token, chatID string) *Telegram {
	return &Telegram{
		token:  token,
		chatID: chatID,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: "https://api.telegram.org",
	}
}

func (t *Telegram) Notify(ctx context.Context, title, message string) error {
	if t == nil {
		return nil
	}
	text := fmt.Sprintf("📡 <b>%s</b>\n%s", escapeHTML(title), escapeHTML(message))
	body := map[string]any{
		"chat_id":                  t.chatID,
		"text":                     text,
		"parse_mode":               "HTML",
		"disable_web_page_preview": true,
	}
	b, _ := json.Marshal(body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/bot%s/sendMessage", t.baseURL, t.token), bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("telegram api status: %s", resp.Status)
	}
	return nil
}

func escapeHTML(s string) string {
	// Minimal escape for Telegram HTML mode.
	r := bytes.NewBuffer(nil)
	for _, ch := range s {
		switch ch {
		case '<':
			r.WriteString("&lt;")
		case '>':
			r.WriteString("&gt;")
		case '&':
			r.WriteString("&amp;")
		default:
			r.WriteRune(ch)
		}
	}
	return r.String()
}
