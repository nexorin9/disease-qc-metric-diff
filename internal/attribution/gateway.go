// Package attribution 是唯一 ModelGateway（OpenAI-compatible）：业务层只调用本包，
// 不依赖任何厂商 SDK。模型只写 attribution，永不写业务 status。
package attribution

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// Request 是归因输入（已脱敏的科室级计数与诊断编码分布）。
type Request struct {
	IndicatorCode      string         `json:"indicator_code"`
	Definition         string         `json:"definition"`
	NumeratorFormula   string         `json:"numerator_formula"`
	DenominatorFormula string         `json:"denominator_formula"`
	SourceRef          string         `json:"source_ref"`
	FilingValue        float64        `json:"filing_value"`
	SystemValue        float64        `json:"system_value"`
	CaseCodes          map[string]int `json:"case_codes"`
	CaliberNote        string         `json:"caliber_note"`
}

// Result 是固定 schema 的归因结果。
type Result struct {
	Summary               string                      `json:"summary"`
	MissingCaseCategories []model.MissingCaseCategory `json:"missing_case_categories"`
	LikelyCaliberReason   string                      `json:"likely_caliber_reason"`
	SuggestedCheck        string                      `json:"suggested_check"`
	Confidence            string                      `json:"confidence"`
	Status                string                      `json:"status"`
	NeedsHumanReview      bool                        `json:"needs_human_review"`
	Meta                  model.ModelMeta             `json:"model_meta"`
}

// Gateway 是业务层唯一依赖的归因接口。
type Gateway interface {
	Explain(ctx context.Context, req Request) (Result, error)
}

// Config 从 MODEL_* 环境变量构造；缺 base_url 或 api_key 明确报错，不切替身。
type Config struct {
	BaseURL     string
	APIKey      string
	Model       string
	Timeout     time.Duration
	BaseDelay   time.Duration
	MaxAttempts int
}

// ConfigFromEnv 读取正式配置。
func ConfigFromEnv() (Config, error) {
	c := Config{
		BaseURL: strings.TrimSpace(os.Getenv("MODEL_BASE_URL")),
		APIKey:  strings.TrimSpace(os.Getenv("MODEL_API_KEY")),
		Model:   os.Getenv("MODEL_NAME"),
	}
	seconds, _ := strconv.Atoi(os.Getenv("MODEL_TIMEOUT_SECONDS"))
	if seconds > 0 {
		c.Timeout = time.Duration(seconds) * time.Second
	}
	if c.BaseURL == "" || c.APIKey == "" {
		missing := []string{}
		if c.BaseURL == "" {
			missing = append(missing, "MODEL_BASE_URL")
		}
		if c.APIKey == "" {
			missing = append(missing, "MODEL_API_KEY")
		}
		return c, fmt.Errorf("模型配置缺失: %s", strings.Join(missing, ", "))
	}
	return c, nil
}

// HTTPGateway 是 OpenAI-compatible 的唯一实现。
type HTTPGateway struct {
	Config Config
	HTTP   *http.Client
}

// New 构造网关。
func New(c Config) *HTTPGateway {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &HTTPGateway{Config: c, HTTP: &http.Client{Timeout: timeout}}
}

// Explain 执行本地脱敏 → 提示组装 → 协议调用 → 结构校验 → 边界校验。
func (g *HTTPGateway) Explain(ctx context.Context, req Request) (Result, error) {
	start := time.Now()
	meta := model.ModelMeta{Model: g.Config.Model, Endpoint: g.Endpoint(), PromptVersion: PromptVersion}
	if err := Redact(req); err != nil {
		meta.Status = "blocked"
		meta.ErrorCode = ErrorCode(err)
		return Result{Status: "skipped", Meta: meta}, err
	}
	body, hash, err := BuildRequest(req, g.Config.Model)
	meta.RequestHash = hash
	if err != nil {
		return Result{Status: "skipped", Meta: meta}, err
	}
	attempts := g.Config.MaxAttempts
	if attempts <= 0 {
		attempts = 3
	}
	base := g.Config.BaseDelay
	if base <= 0 {
		base = time.Millisecond
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.Endpoint(), bytes.NewReader(body))
		if err != nil {
			return Result{Status: "skipped", Meta: meta}, &Error{Code: ErrConnection, Err: err}
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+g.Config.APIKey)
		resp, err := g.HTTP.Do(httpReq)
		if err != nil {
			lastErr = classifyTransport(err)
			meta.ErrorCode = ErrorCode(lastErr)
			if !Retryable(lastErr) || attempt == attempts-1 {
				break
			}
			time.Sleep(growth(base, attempt))
			continue
		}
		raw, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = &Error{Code: ErrConnection, Err: readErr}
			meta.ErrorCode = ErrConnection
			if attempt == attempts-1 {
				break
			}
			time.Sleep(growth(base, attempt))
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			lastErr = classifyStatus(resp.StatusCode, string(raw))
			meta.ErrorCode = ErrorCode(lastErr)
			if !Retryable(lastErr) || attempt == attempts-1 {
				break
			}
			time.Sleep(growth(base, attempt))
			continue
		}
		result, err := ParseResponse(raw)
		if err != nil {
			meta.Status = "schema_mismatch"
			meta.ErrorCode = ErrorCode(err)
			return Result{Status: "skipped", Meta: meta}, err
		}
		if err := CheckBoundary(result); err != nil {
			meta.Status = "boundary_violation"
			meta.ErrorCode = ErrorCode(err)
			return Result{Status: "skipped", Meta: meta}, err
		}
		result.Status = "ok"
		result.Meta = meta
		result.Meta.Status = "ok"
		result.Meta.LatencyMS = time.Since(start).Milliseconds()
		result.Confidence = ConfidenceTier(result.Confidence)
		result.NeedsHumanReview = result.Confidence == "low"
		return result, nil
	}
	meta.Status = "failed"
	if lastErr == nil {
		lastErr = &Error{Code: ErrConnection, Err: fmt.Errorf("no response")}
	}
	return Result{Status: "skipped", Meta: meta}, lastErr
}

// Endpoint 返回正式 chat/completions 端点。
func (g *HTTPGateway) Endpoint() string {
	return strings.TrimRight(g.Config.BaseURL, "/") + "/v1/chat/completions"
}

// ParseResponse 兼容完整 chat/completions 响应与裸 JSON 响应（协议替身用）。
func ParseResponse(raw []byte) (Result, error) {
	var envelope struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	var content string
	if json.Unmarshal(raw, &envelope) == nil && len(envelope.Choices) > 0 && envelope.Choices[0].Message.Content != "" {
		content = envelope.Choices[0].Message.Content
	} else {
		content = string(raw)
	}
	var out Result
	dec := json.NewDecoder(strings.NewReader(content))
	if err := dec.Decode(&out); err != nil {
		return Result{}, &Error{Code: ErrUnparseable, Err: fmt.Errorf("归因响应不可解析: %w", err)}
	}
	if out.Summary == "" || out.LikelyCaliberReason == "" || out.SuggestedCheck == "" || out.Confidence == "" {
		return Result{}, &Error{Code: ErrSchemaMismatch, Err: fmt.Errorf("归因响应缺必填字段")}
	}
	if out.MissingCaseCategories == nil {
		out.MissingCaseCategories = []model.MissingCaseCategory{}
	}
	return out, nil
}
