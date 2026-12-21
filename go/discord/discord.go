// Package discord は、Discord のチャンネルに通知を送る。
package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// maxContent は、Discord が 1 つのメッセージで受け付ける文字数。
const maxContent = 2000

// Client は、Bot として 1 つのチャンネルに投稿する。Token が空なら何も送らない。
type Client struct {
	Token     string
	ChannelID string
	BaseURL   string
}

// Notify は、content を投稿する。失敗しても、もとの操作は止めずにログへ残す。
func (c *Client) Notify(ctx context.Context, content string) {
	if c.Token == "" {
		return
	}
	if err := c.post(ctx, content); err != nil {
		slog.ErrorContext(ctx, "Discord に通知できない", "error", err)
	}
}

func (c *Client) post(ctx context.Context, content string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if runes := []rune(content); len(runes) > maxContent {
		content = string(runes[:maxContent-3]) + "..."
	}
	body, err := json.Marshal(map[string]any{
		"content": content,
		// 誰でも登録して投稿できるので、@everyone などで全員に通知が飛ばないようにする
		"allowed_mentions": map[string]any{"parse": []string{}},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.BaseURL+"/channels/"+c.ChannelID+"/messages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+strings.TrimPrefix(c.Token, "Bot "))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "DiscordBot (https://github.com/tabo-syu/bookmarks, 1.0)")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 500))
		return fmt.Errorf("%s: %s", res.Status, detail)
	}
	return nil
}
