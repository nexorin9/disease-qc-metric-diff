// Package regression 是归因回归对照集：固定输入 + 期望要点，产出命中率与逐条明细。
package regression

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/attribution"
)

//go:embed cases.json
var casesFS embed.FS

// Case 是一条归因回归用例。
type Case struct {
	ID       string              `json:"id"`
	Category string              `json:"category"`
	Request  attribution.Request `json:"request"`
	Expect   []string            `json:"expect"`
}

// Detail 是逐条比对明细。
type Detail struct {
	ID      string   `json:"id"`
	Hit     bool     `json:"hit"`
	Missing []string `json:"missing,omitempty"`
	Output  string   `json:"output"`
}

// Report 是命中率报告。
type Report struct {
	Total   int      `json:"total"`
	Hits    int      `json:"hits"`
	Rate    float64  `json:"rate"`
	Details []Detail `json:"details"`
}

// LoadCases 读取内嵌对照集。
func LoadCases() ([]Case, error) {
	raw, err := casesFS.ReadFile("cases.json")
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Cases []Case `json:"cases"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Cases, nil
}

// Run 用指定网关跑对照集并比对期望要点。
func Run(ctx context.Context, gw attribution.Gateway) (Report, error) {
	cases, err := LoadCases()
	if err != nil {
		return Report{}, err
	}
	report := Report{Total: len(cases), Details: []Detail{}}
	for _, c := range cases {
		result, err := gw.Explain(ctx, c.Request)
		text := result.Summary + " " + result.LikelyCaliberReason + " " + result.SuggestedCheck
		missing := []string{}
		for _, keyword := range c.Expect {
			if !strings.Contains(text, keyword) {
				missing = append(missing, keyword)
			}
		}
		hit := err == nil && len(missing) == 0
		if hit {
			report.Hits++
		}
		report.Details = append(report.Details, Detail{ID: c.ID, Hit: hit, Missing: missing, Output: text})
	}
	if report.Total > 0 {
		report.Rate = float64(report.Hits) / float64(report.Total)
	}
	return report, nil
}

// WriteMarkdown 把命中率与明细写成可复现报告。
func WriteMarkdown(report Report, path string) error {
	if dir := filepath.Dir(path); dir != "" {
		_ = os.MkdirAll(dir, 0755)
	}
	var b strings.Builder
	b.WriteString("# 归因回归对照报告\n\n")
	fmt.Fprintf(&b, "总用例 %d，命中 %d，命中率 %.1f%%\n\n", report.Total, report.Hits, report.Rate*100)
	b.WriteString("| 用例 | 命中 | 缺失要点 | 输出摘要 |\n|---|---|---|---|\n")
	for _, d := range report.Details {
		status := "否"
		if d.Hit {
			status = "是"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", d.ID, status, strings.Join(d.Missing, ","), strings.ReplaceAll(d.Output, "|", "/"))
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}
