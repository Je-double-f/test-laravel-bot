package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"monitor-bot/internal/application/dto"
	"monitor-bot/internal/domain"
)

type Client struct {
	base, key string
	client    *http.Client
}

func New(base, key string) *Client {
	return &Client{strings.TrimRight(base, "/"), key, &http.Client{Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (c *Client) call(ctx context.Context, method, path string, actor int64, body, out any) error {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return domain.ErrInput
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, &buf)
	if err != nil {
		return domain.ErrBackend
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if path != "/health" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	if actor > 0 {
		req.Header.Set("X-Telegram-Id", strconv.FormatInt(actor, 10))
	}
	res, err := c.client.Do(req)
	if err != nil {
		return domain.ErrBackend
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 401, 403:
		return domain.ErrAccess
	case 404:
		return domain.ErrNotFound
	case 422, 409:
		return domain.ErrInput
	case 429:
		return domain.ErrBusy
	}
	if res.StatusCode != 200 {
		return domain.ErrBackend
	}
	var envelope struct{ Data json.RawMessage }
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&envelope) != nil || len(envelope.Data) == 0 {
		return domain.ErrBackend
	}
	if out != nil && json.Unmarshal(envelope.Data, out) != nil {
		return domain.ErrBackend
	}
	return nil
}

func (c *Client) Profile(ctx context.Context, id int64) (u dto.User, err error) {
	err = c.call(ctx, "GET", "/bot/me", id, nil, &u)
	return
}
func (c *Client) Bind(ctx context.Context, id int64, code string) (u dto.User, err error) {
	err = c.call(ctx, "POST", "/bot/bind", 0, map[string]any{"telegram_id": id, "code": code}, &u)
	return
}
func (c *Client) ResetCode(ctx context.Context, id int64) (string, error) {
	var v struct{ Code string }
	err := c.call(ctx, "POST", "/bot/reset", id, nil, &v)
	return v.Code, err
}
func (c *Client) Users(ctx context.Context, id int64, page int) (u []dto.User, err error) {
	err = c.call(ctx, "GET", "/bot/users?page="+strconv.Itoa(page), id, nil, &u)
	return
}
func (c *Client) SetStatus(ctx context.Context, id, uid int64, status string) (u dto.User, err error) {
	err = c.call(ctx, "PATCH", "/bot/users/"+strconv.FormatInt(uid, 10)+"/status", id, map[string]string{"status": status}, &u)
	return
}
func (c *Client) Logs(ctx context.Context, id int64, onlyErrors bool, page int) (items []dto.Log, err error) {
	path := "/bot/logs"
	if onlyErrors {
		path = "/bot/errors"
	}
	err = c.call(ctx, "GET", path+"?page="+strconv.Itoa(page), id, nil, &items)
	return
}
func (c *Client) Log(ctx context.Context, id, logID int64) (l dto.Log, err error) {
	err = c.call(ctx, "GET", "/bot/logs/"+strconv.FormatInt(logID, 10), id, nil, &l)
	return
}
func (c *Client) Stats(ctx context.Context, id int64) (s dto.Statistics, err error) {
	err = c.call(ctx, "GET", "/bot/stats", id, nil, &s)
	return
}
func (c *Client) Health(ctx context.Context) (string, error) {
	var data struct{ Status string }
	if c.call(ctx, "GET", "/health", 0, nil, &data) != nil || (data.Status != "UP" && data.Status != "DEGRADED") {
		return "DOWN", domain.ErrBackend
	}
	return data.Status, nil
}
func (c *Client) Recipients(ctx context.Context) (ids []int64, err error) {
	err = c.call(ctx, "GET", "/bot/recipients", 0, nil, &ids)
	return
}
func (c *Client) Claim(ctx context.Context) (alerts []dto.Alert, err error) {
	err = c.call(ctx, "POST", "/bot/alerts/claim", 0, nil, &alerts)
	return
}
func (c *Client) Ack(ctx context.Context, a dto.Alert, failed bool) error {
	return c.call(ctx, "POST", "/bot/alerts/"+strconv.FormatInt(a.ID, 10)+"/ack", 0, map[string]any{"lease": a.Lease, "failed": failed}, nil)
}
func (c *Client) Report(ctx context.Context, code string) error {
	type frame struct {
		File     string `json:"file"`
		Line     int    `json:"line"`
		Function string `json:"function"`
	}
	var trace []frame
	for i := 1; i <= 10; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}
		fn := runtime.FuncForPC(pc)
		if fn == nil || !strings.HasPrefix(fn.Name(), "monitor-bot/") {
			continue
		}
		parts := strings.Split(fn.Name(), ".")
		name := parts[len(parts)-1]
		trace = append(trace, frame{filepath.Base(file), line, name})
	}
	if trace == nil {
		trace = []frame{}
	}
	return c.call(ctx, "POST", "/bot/events", 0, map[string]any{"code": code, "trace": trace}, nil)
}
