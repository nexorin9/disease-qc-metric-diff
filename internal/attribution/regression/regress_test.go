package regression

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chaosforge/disease-qc-metric-diff/internal/attribution"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

type fakeGateway struct{}

func (fakeGateway) Explain(ctx context.Context, req attribution.Request) (attribution.Result, error) {
	return attribution.Result{
		Summary:             "转科病例与分母口径、编码分布偏移需要人工核查",
		LikelyCaliberReason: "分母口径采用出院患者而非出院手术患者，口径说明缺失",
		SuggestedCheck:      "核查科室口径说明与诊断编码分布",
		Confidence:          "high", Status: "ok",
		MissingCaseCategories: []model.MissingCaseCategory{},
	}, nil
}

func TestAttribution_Regression_Threshold(t *testing.T) {
	cases, err := LoadCases()
	if err != nil || len(cases) != 12 {
		t.Fatalf("cases=%d err=%v", len(cases), err)
	}
	report, err := Run(context.Background(), fakeGateway{})
	if err != nil || report.Total != 12 || report.Rate < 0.9 {
		t.Fatalf("report=%+v err=%v", report, err)
	}
	for _, d := range report.Details {
		if len(d.Output) == 0 {
			t.Fatalf("detail %s empty", d.ID)
		}
	}
	path := filepath.Join(t.TempDir(), "reports", "attribution_regression.md")
	if err := WriteMarkdown(report, path); err != nil {
		t.Fatal(err)
	}
	if raw, _ := osReadFile(path); !strings.Contains(raw, "命中率") {
		t.Fatal("markdown report missing rate")
	}
}

func osReadFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	return string(raw), err
}
