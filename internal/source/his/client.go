// Package source/his 是 HIS 系统数的正式出站读客户端：URL / 头 / 字段规范来自 spec.md，
// 凭据只从环境变量读取；httptest 替身只允许出现在 _test.go。
package his

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Config 从环境变量构造正式客户端配置；缺项直接报错，不降级替身。
func ConfigFromEnv() (Config, error) {
	c := Config{
		BaseURL: strings.TrimSpace(os.Getenv("HIS_BASE_URL")),
		Token:   strings.TrimSpace(os.Getenv("HIS_API_TOKEN")),
	}
	if c.BaseURL == "" || c.Token == "" {
		missing := []string{}
		if c.BaseURL == "" {
			missing = append(missing, "HIS_BASE_URL")
		}
		if c.Token == "" {
			missing = append(missing, "HIS_API_TOKEN")
		}
		return c, fmt.Errorf("HIS 配置缺失: %s", strings.Join(missing, ", "))
	}
	return c, nil
}

// Config 是 HIS 客户端配置。
type Config struct {
	BaseURL     string
	Token       string
	Timeout     time.Duration
	BaseDelay   time.Duration
	MaxAttempts int
}

func (c Config) timeout() time.Duration {
	if c.Timeout > 0 {
		return c.Timeout
	}
	return 5 * time.Second
}

// Client 是正式 HIS 客户端。
type Client struct {
	Config  Config
	HTTP    *http.Client
	Metrics Metrics
}

// NewClient 构造客户端，保留真实外发能力。
func NewClient(c Config) *Client {
	return &Client{Config: c, HTTP: &http.Client{Timeout: c.timeout()}}
}

// Fetch 读取一格系统数；5xx 与超时指数退避重试，4xx 不重试。
func (c *Client) Fetch(ctx context.Context, period, dept, indicator string) ([]model.SystemRow, error) {
	q := url.Values{}
	q.Set("period", period)
	q.Set("dept_code", dept)
	q.Set("indicator_code", indicator)
	target := strings.TrimRight(c.Config.BaseURL, "/") + "/api/v1/quality-statistics?" + q.Encode()

	attempts := c.Config.MaxAttempts
	if attempts <= 0 {
		attempts = 3
	}
	base := c.Config.BaseDelay
	if base <= 0 {
		base = 10 * time.Millisecond
	}
	var last error
	for attempt := 0; attempt < attempts; attempt++ {
		c.Metrics.Targets++
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return nil, &Error{Code: ErrConnection, Err: err}
		}
		req.Header.Set("Authorization", "Bearer "+c.Config.Token)
		req.Header.Set("Accept", "application/json")
		resp, err := c.HTTP.Do(req)
		if err != nil {
			last = classifyTransport(err)
			c.Metrics.Failures++
			if !shouldRetry(last) || attempt == attempts-1 {
				return nil, last
			}
			time.Sleep(backoff(base, attempt))
			continue
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			last = &Error{Code: ErrConnection, Err: readErr}
			c.Metrics.Failures++
			if attempt == attempts-1 {
				return nil, last
			}
			time.Sleep(backoff(base, attempt))
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			last = classifyStatus(resp.StatusCode, string(body))
			c.Metrics.Failures++
			if !shouldRetry(last) || attempt == attempts-1 {
				return nil, last
			}
			time.Sleep(backoff(base, attempt))
			continue
		}
		rows, err := ParseResponse(body, period, dept)
		if err != nil {
			return nil, err
		}
		c.Metrics.RecordRows(rows, indicator)
		return rows, nil
	}
	return nil, last
}

// QueryURL 返回正式请求 URL，便于契约测试与 RUNBOOK 核对。
func QueryURL(baseURL, period, dept, indicator string) string {
	q := url.Values{}
	q.Set("period", period)
	q.Set("dept_code", dept)
	q.Set("indicator_code", indicator)
	return strings.TrimRight(baseURL, "/") + "/api/v1/quality-statistics?" + q.Encode()
}

// parseIntPath 供响应解析使用。
func parseIntPath(v interface{}) (int, error) {
	switch n := v.(type) {
	case float64:
		return int(n), nil
	case json.Number:
		return strconv.Atoi(n.String())
	case int:
		return n, nil
	default:
		return 0, fmt.Errorf("not an integer: %v", v)
	}
}
