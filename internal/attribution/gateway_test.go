package attribution

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

const goodJSON = `{"summary":"少报主要手术填写正确病例","missing_case_categories":[{"code":"I21","label":"转科病例","count":8}],"likely_caliber_reason":"分母口径采用出院患者而非出院手术患者","suggested_check":"核对分母统计窗口","confidence":"0.8"}`

func testGateway(url string, attempts int) *HTTPGateway {
	return New(Config{BaseURL: url, APIKey: "secret", Model: "local-model", MaxAttempts: attempts, BaseDelay: time.Millisecond})
}

func explainBody(content string) string {
	payload := map[string]interface{}{"choices": []map[string]interface{}{{"message": map[string]string{"content": content}}}}
	raw, _ := json.Marshal(payload)
	return string(raw)
}

func TestGateway_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(60 * time.Millisecond)
		fmt.Fprint(w, explainBody(goodJSON))
	}))
	defer srv.Close()
	g := New(Config{BaseURL: srv.URL, APIKey: "k", Timeout: 5 * time.Millisecond, MaxAttempts: 1})
	_, err := g.Explain(context.Background(), Request{IndicatorCode: "MER-TQ-05"})
	if ErrorCode(err) != ErrTimeout {
		t.Fatalf("expected timeout, got %v", err)
	}
}

func TestGateway_RetryOn5xx(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(503)
	}))
	defer srv.Close()
	_, err := testGateway(srv.URL, 3).Explain(context.Background(), Request{IndicatorCode: "X"})
	if ErrorCode(err) != ErrServer || atomic.LoadInt32(&calls) != 3 {
		t.Fatalf("code=%s calls=%d", ErrorCode(err), calls)
	}
}

func TestGateway_SchemaMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, explainBody(`{"summary":"only"}`))
	}))
	defer srv.Close()
	g := testGateway(srv.URL, 1)
	_, err := g.Explain(context.Background(), Request{IndicatorCode: "X"})
	if ErrorCode(err) != ErrSchemaMismatch {
		t.Fatalf("expected schema mismatch, got %v", err)
	}
	var calls int32
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		fmt.Fprint(w, "not-json")
	}))
	defer srv2.Close()
	_, err = testGateway(srv2.URL, 3).Explain(context.Background(), Request{IndicatorCode: "X"})
	if ErrorCode(err) != ErrUnparseable || calls != 1 {
		t.Fatalf("unparseable must not retry: %v %d", err, calls)
	}
}

func TestGateway_Contract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("path/header wrong: %s %v", r.URL.Path, r.Header)
		}
		body := make([]byte, 4096)
		n, _ := r.Body.Read(body)
		text := string(body[:n])
		if !strings.Contains(text, "response_format") || !strings.Contains(text, "MER-TQ-05") {
			t.Errorf("request body wrong: %s", text)
		}
		fmt.Fprint(w, explainBody(goodJSON))
	}))
	defer srv.Close()
	result, err := testGateway(srv.URL, 1).Explain(context.Background(), Request{IndicatorCode: "MER-TQ-05", CaseCodes: map[string]int{"I21": 3}})
	if err != nil || result.Summary == "" || result.Confidence != "high" || result.Meta.RequestHash == "" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestAttribution_Prompt_Assembly(t *testing.T) {
	body, hash, err := BuildRequest(Request{IndicatorCode: "MER-TQ-05", Definition: "主要手术填写正确率", NumeratorFormula: "填写正确数", DenominatorFormula: "同期出院手术患者病历总数", SourceRef: "国卫办医函〔2021〕28号", CaseCodes: map[string]int{"I21": 3}, CaliberNote: strings.Repeat("说明", 150)}, "m")
	if err != nil || !strings.Contains(string(body), "同期出院手术患者病历总数") || !strings.Contains(string(body), "I21:3") || hash == "" {
		t.Fatalf("prompt assembly failed: %v %s", err, hash)
	}
	note, truncated := TruncateNote(strings.Repeat("说明", 150), 200)
	if !truncated || len([]rune(note)) != 200 {
		t.Fatal("note truncation failed")
	}
}

func TestAttribution_Redact_Blocks_PatientIdentifiers(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { atomic.AddInt32(&calls, 1) }))
	defer srv.Close()
	_, err := testGateway(srv.URL, 1).Explain(context.Background(), Request{IndicatorCode: "X", CaliberNote: "患者姓名: 张三, 住院号 12345"})
	if ErrorCode(err) != ErrRedactBlocked || calls != 0 {
		t.Fatalf("redact must block before outbound: %v calls=%d", err, calls)
	}
}

func TestAttribution_SchemaMismatch(t *testing.T) {
	_, err := ParseResponse([]byte(`{"summary":"x","confidence":"high"}`))
	if ErrorCode(err) != ErrSchemaMismatch {
		t.Fatal(err)
	}
}

func TestAttribution_Confidence_Tiers(t *testing.T) {
	for input, want := range map[string]string{"high": "high", "0.6": "medium", "unknown": "low"} {
		if got := ConfidenceTier(input); got != want {
			t.Fatalf("%s -> %s want %s", input, got, want)
		}
	}
}

func TestAttribution_Boundary_RejectsClinicalAdvice(t *testing.T) {
	r := Result{Summary: "建议服用阿司匹林", LikelyCaliberReason: "x", SuggestedCheck: "y"}
	if ErrorCode(CheckBoundary(r)) != ErrBoundary {
		t.Fatal("clinical advice must be rejected")
	}
}

func TestAttribution_DegradeMatrix(t *testing.T) {
	if len(DegradeMatrix) != 7 {
		t.Fatalf("matrix must have 7 rows, got %d", len(DegradeMatrix))
	}
	for _, row := range DegradeMatrix {
		d := &model.Discrepancy{Status: model.StatusDetected}
		ApplyDegrade(d, row.ErrorCode)
		if d.Status != model.StatusDetected || d.Attribution.Status != "skipped" || d.Attribution.ErrorCode != row.ErrorCode {
			t.Fatalf("degrade row failed: %+v %+v", row, d)
		}
	}
}

func TestAttribution_E2E_NoWritebackOnModelFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer srv.Close()
	d := &model.Discrepancy{Status: model.StatusDetected}
	_, err := testGateway(srv.URL, 1).Explain(context.Background(), Request{IndicatorCode: "X"})
	if err == nil {
		t.Fatal("expected failure")
	}
	ApplyDegrade(d, ErrorCode(err))
	writebacks, notifications := 0, 0
	if d.Status != model.StatusDetected {
		writebacks = 1
	}
	if d.Status == model.StatusConfirmed {
		notifications = 1
	}
	if d.Attribution.Status != "skipped" || writebacks != 0 || notifications != 0 {
		t.Fatal("model failure must not advance state or write back")
	}
}

func TestAttribution_StateGuard_NoStatusMutation(t *testing.T) {
	// 归因层只暴露 ApplyDegrade，且该函数只写 Attribution 字段。
	d := &model.Discrepancy{Status: model.StatusPendingReview}
	ApplyDegrade(d, ErrTimeout)
	if d.Status != model.StatusPendingReview {
		t.Fatal("attribution path mutated business status")
	}
}
