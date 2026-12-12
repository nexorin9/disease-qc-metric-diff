package ingest

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// SystemFileAdapter 读取院内系统导出的系统数文件（.json / .csv）。
type SystemFileAdapter struct{}

// Name 返回形态名。
func (SystemFileAdapter) Name() string { return "system_file" }

// Read 读取系统侧导出文件。
func (a SystemFileAdapter) Read(path string) ([]model.SystemRow, []model.RowError, error) {
	if strings.HasSuffix(strings.ToLower(path), ".csv") {
		return csvSystemRows(path)
	}
	objs, err := readJSONObjects(path)
	if err != nil {
		return nil, nil, err
	}
	return jsonSystemRows(path, objs)
}

// SystemHTTPAdapter 是系统侧系统数的真实出站读客户端。
//
// 协议（与 spec.md 一致）：
//
//	GET {HIS_BASE_URL}/api/v1/quality-statistics?period={yyyy-mm}&dept_code={dept}&indicator_code={code}
//	请求头: Authorization: Bearer {HIS_API_TOKEN}、Accept: application/json
//	响应体: {"items":[{dept_code, indicator_code, period, numerator, denominator,
//	                 caliber_version, caliber_note, case_codes{}, stats_window{from,to}}]}
//
// 凭据从环境变量读，代码里不出现真值。5xx 与超时退避重试，4xx 不重试。
type SystemHTTPAdapter struct {
	BaseURL string
	Token   string
	Period  string
	Dept    string
	Client  *http.Client
	Retries int
}

// Name 返回形态名。
func (SystemHTTPAdapter) Name() string { return "his_http" }

// Read 调用 HIS 病案统计接口并解析系统数。
func (a SystemHTTPAdapter) Read(baseURL string) ([]model.SystemRow, []model.RowError, error) {
	if a.BaseURL != "" {
		baseURL = a.BaseURL
	}
	if baseURL == "" {
		return nil, nil, fmt.Errorf("HIS_BASE_URL 未配置，无法读取系统数")
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/api/v1/quality-statistics"
	q := url.Values{}
	if a.Period != "" {
		q.Set("period", a.Period)
	}
	if a.Dept != "" {
		q.Set("dept_code", a.Dept)
	}
	if len(q) > 0 {
		endpoint += "?" + q.Encode()
	}
	client := a.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	retries := a.Retries
	if retries <= 0 {
		retries = 3
	}
	var lastErr error
	for attempt := 0; attempt < retries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, nil, fmt.Errorf("构造 HIS 请求 %s: %w", endpoint, err)
		}
		req.Header.Set("Accept", "application/json")
		if a.Token != "" {
			req.Header.Set("Authorization", "Bearer "+a.Token)
		}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("HIS 请求 %s 失败: %w", endpoint, err)
			continue // 超时 / 网络错误 → 重试
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("读取 HIS 响应体: %w", readErr)
			continue
		}
		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("HIS 返回 %d: %s", resp.StatusCode, truncate(string(body), 200))
			continue // 5xx → 重试
		}
		if resp.StatusCode >= 400 {
			// 4xx 不重试：记错误码与响应摘要。
			return nil, nil, fmt.Errorf("HIS 返回 %d: %s", resp.StatusCode, truncate(string(body), 200))
		}
		objs, err := parseItems(body)
		if err != nil {
			return nil, nil, err
		}
		return jsonSystemRows(endpoint, objs)
	}
	return nil, nil, fmt.Errorf("HIS 读取失败（重试 %d 次）: %w", retries, lastErr)
}

// parseItems 解析 HIS 响应体，接受 {"items":[...]} 与裸数组。
func parseItems(body []byte) ([]map[string]any, error) {
	objs, err := readJSONObjectsFromBytes(body, "his_response")
	if err != nil {
		return nil, fmt.Errorf("解析 HIS 响应体: %w", err)
	}
	return objs, nil
}

// truncate 截断长文本，用于错误摘要。
func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
