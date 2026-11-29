package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Telegram forwards pawn evidence videos to a Telegram group through a bot. It is disabled (Enabled()
// returns false) until TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID are set.
type Telegram struct {
	token  string
	chatID string
	client *http.Client
}

func NewTelegram(token, chatID string) *Telegram {
	return &Telegram{token: token, chatID: chatID, client: &http.Client{Timeout: 5 * time.Minute}}
}

func (t *Telegram) Enabled() bool { return t != nil && t.token != "" && t.chatID != "" }

// SendVideo uploads the file at path with a caption (plain text, max 1024 chars).
func (t *Telegram) SendVideo(ctx context.Context, path, caption string) error {
	if !t.Enabled() {
		return errors.New("telegram belum dikonfigurasi")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("chat_id", t.chatID)
	if len(caption) > 1024 {
		caption = caption[:1024]
	}
	_ = w.WriteField("caption", caption)
	_ = w.WriteField("supports_streaming", "true")
	part, err := w.CreateFormFile("video", filepath.Base(path))
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, f); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("https://api.telegram.org/bot%s/sendVideo", t.token), &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, err := t.client.Do(req)
	if err != nil {
		// Strip the URL (it contains the bot token) from transport errors before they reach logs.
		var uerr interface{ Unwrap() error }
		if errors.As(err, &uerr) && uerr.Unwrap() != nil {
			return fmt.Errorf("telegram: %v", uerr.Unwrap())
		}
		return errors.New("telegram: request gagal")
	}
	defer res.Body.Close()
	var out struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&out)
	if !out.OK {
		return fmt.Errorf("telegram: %s (HTTP %d)", out.Description, res.StatusCode)
	}
	return nil
}
