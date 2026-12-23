package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/domain"
	"net/http"
	"time"
)

type Client struct {
	base   string
	client *http.Client
}

func New(token string) *Client {
	return &Client{"https://api.telegram.org/bot" + token + "/", &http.Client{Timeout: 35 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Never propagate request URLs or error bodies. The Telegram token is part of the URL.
func (c *Client) call(ctx context.Context, method string, v, out any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return domain.ErrInput
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.base+method, bytes.NewReader(body))
	if err != nil {
		return domain.ErrTelegram
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.client.Do(req)
	if err != nil {
		return domain.ErrTelegram
	}
	defer res.Body.Close()
	var data struct {
		OK     bool
		Result json.RawMessage
		Error  int `json:"error_code"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&data) != nil {
		return domain.ErrTelegram
	}
	if !data.OK {
		if method == "sendMessage" && (data.Error == 403 || data.Error == 400) {
			return domain.ErrUnreachable
		}
		return domain.ErrTelegram
	}
	if out != nil && json.Unmarshal(data.Result, out) != nil {
		return domain.ErrTelegram
	}
	return nil
}

type person struct {
	ID  int64
	Bot bool `json:"is_bot"`
}
type incoming struct {
	From person
	Chat struct {
		ID   int64
		Type string
	}
	Text string
}
type rawUpdate struct {
	ID       int64 `json:"update_id"`
	Message  *incoming
	Callback *struct {
		ID, Data string
		From     person
		Message  *incoming
	} `json:"callback_query"`
}

func (raw rawUpdate) parse() dto.Update {
	u := dto.Update{ID: raw.ID}
	m := raw.Message
	var from person
	if cb := raw.Callback; cb != nil {
		m = cb.Message
		from = cb.From
		u.Text = cb.Data
		u.CallbackID = cb.ID
	} else if m != nil {
		from = m.From
		u.Text = m.Text
	}
	if m != nil && m.Chat.Type == "private" && !from.Bot && from.ID > 0 && from.ID == m.Chat.ID {
		u.ChatID = from.ID
	}
	return u
}
func (c *Client) Poll(ctx context.Context, offset int64) ([]dto.Update, error) {
	var batch []rawUpdate
	err := c.call(ctx, "getUpdates", map[string]any{"timeout": 25, "offset": offset, "limit": 20, "allowed_updates": []string{"message", "callback_query"}}, &batch)
	if err != nil {
		return nil, err
	}
	result := make([]dto.Update, 0, len(batch))
	for _, u := range batch {
		result = append(result, u.parse())
	}
	return result, nil
}
func (c *Client) Answer(ctx context.Context, id string) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	_ = c.call(ctx, "answerCallbackQuery", map[string]any{"callback_query_id": id}, nil)
}
func (c *Client) Send(ctx context.Context, id int64, m dto.Message) error {
	ctx, cancel := context.WithTimeout(ctx, 9*time.Second)
	defer cancel()
	text := []rune(m.Text)
	if len(text) > 3800 {
		text = text[:3800]
	}
	payload := map[string]any{"chat_id": id, "text": string(text), "protect_content": true, "link_preview_options": map[string]bool{"is_disabled": true}}
	if len(m.Buttons) > 0 {
		var rows [][]map[string]string
		for _, b := range m.Buttons {
			rows = append(rows, []map[string]string{{"text": b.Label, "callback_data": b.Action}})
		}
		payload["reply_markup"] = map[string]any{"inline_keyboard": rows}
	}
	return c.call(ctx, "sendMessage", payload, nil)
}
