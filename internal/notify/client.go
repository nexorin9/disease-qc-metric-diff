// Package notify 是定向通知队列：只有 confirmed 条目才能入队，四项计数沿用参考实现语义。
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Message 是定向通知正文。
type Message struct {
	DeptCode      string `json:"dept_code"`
	DiscrepancyID string `json:"discrepancy_id"`
	Channel       string `json:"channel"`
	Title         string `json:"title"`
	Body          string `json:"body"`
}

// Config 只从环境变量读取。
type Config struct {
	BaseURL string
	Token   string
}

// ConfigFromEnv 读取正式通知配置。
func ConfigFromEnv() (Config, error) {
	c := Config{BaseURL: strings.TrimSpace(os.Getenv("NOTIFY_BASE_URL")), Token: strings.TrimSpace(os.Getenv("NOTIFY_API_TOKEN"))}
	if c.BaseURL == "" || c.Token == "" {
		missing := []string{}
		if c.BaseURL == "" {
			missing = append(missing, "NOTIFY_BASE_URL")
		}
		if c.Token == "" {
			missing = append(missing, "NOTIFY_API_TOKEN")
		}
		return c, fmt.Errorf("通知配置缺失: %s", strings.Join(missing, ", "))
	}
	return c, nil
}

// Client 是正式出站客户端。
type Client struct {
	Config Config
	HTTP   *http.Client
}

// NewClient 构造客户端。
func NewClient(c Config) *Client {
	return &Client{Config: c, HTTP: &http.Client{Timeout: 5 * time.Second}}
}

// Send 发送一条定向通知。
func (c *Client) Send(ctx context.Context, m Message) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	target := strings.TrimRight(c.Config.BaseURL, "/") + "/api/v1/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Config.Token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("通知返回 HTTP %d", resp.StatusCode)
	}
	return nil
}
