package ledger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Client 是质控差异台账的正式出站客户端。
type Client struct {
	Config Config
	HTTP   *http.Client
}

// NewClient 构造客户端。
func NewClient(c Config) *Client {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Client{Config: c, HTTP: &http.Client{Timeout: timeout}}
}

// WritebackBody 是出站写的最小字段集。
type WritebackBody struct {
	DeptCode       string            `json:"dept_code"`
	IndicatorCode  string            `json:"indicator_code"`
	Period         string            `json:"period"`
	FilingValue    *float64          `json:"filing_value"`
	SystemValue    *float64          `json:"system_value"`
	Delta          *float64          `json:"delta"`
	CaliberVersion string            `json:"caliber_version"`
	AnomalyKind    string            `json:"anomaly_kind"`
	Attribution    model.Attribution `json:"attribution"`
	Status         string            `json:"status"`
}

// Write 向质控差异台账写入一条差异条目。
func (c *Client) Write(ctx context.Context, d model.Discrepancy) error {
	body := WritebackBody{
		DeptCode: d.Key.DeptCode, IndicatorCode: d.Key.IndicatorCode, Period: d.Key.Period,
		FilingValue: d.FilingValue, SystemValue: d.SystemValue, Delta: d.Delta,
		CaliberVersion: d.CaliberVersion, AnomalyKind: d.AnomalyKind, Attribution: d.Attribution,
		Status: model.StatusPendingReview,
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	target := strings.TrimRight(c.Config.BaseURL, "/") + "/api/v1/metric-discrepancies"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Config.Token)
	req.Header.Set("Idempotency-Key", IdempotencyKey(d.Key))
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("台账出站写返回 HTTP %d", resp.StatusCode)
	}
	return nil
}

// Confirm 人工确认回写；只有确认成功后才允许通知。
func (c *Client) Confirm(ctx context.Context, id, confirmedBy, note string) error {
	raw, err := json.Marshal(map[string]string{"confirmed_by": confirmedBy, "note": note})
	if err != nil {
		return err
	}
	target := fmt.Sprintf("%s/api/v1/metric-discrepancies/%s/confirm", strings.TrimRight(c.Config.BaseURL, "/"), id)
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
		return fmt.Errorf("台账确认返回 HTTP %d", resp.StatusCode)
	}
	return nil
}
