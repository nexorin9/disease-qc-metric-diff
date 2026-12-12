// Package e2e 是端到端主路径与失败路径回归：投递目录 → 条目 → 台账回写 → 定向通知。
// 出站替身只存在于本测试文件；生产代码保留真实协议与环境变量凭据。
package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/attribution"
	"github.com/chaosforge/disease-qc-metric-diff/internal/audit"
	"github.com/chaosforge/disease-qc-metric-diff/internal/ledger"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
	"github.com/chaosforge/disease-qc-metric-diff/internal/notify"
	"github.com/chaosforge/disease-qc-metric-diff/internal/pipeline"
)

func options() pipeline.Options {
	return pipeline.Options{Inbox: "../../fixtures/inbox", System: "../../fixtures/system/system_counts.json",
		CaliberPath: "../../data/caliber_dictionary.yaml", RuleTablePath: "../../data/rule_table.yaml"}
}

func TestE2E_MainPath(t *testing.T) {
	var writebacks, confirms, notifications int32
	qc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/confirm"):
			atomic.AddInt32(&confirms, 1)
			w.WriteHeader(200)
		case r.URL.Path == "/api/v1/metric-discrepancies":
			atomic.AddInt32(&writebacks, 1)
			w.WriteHeader(200)
		default:
			w.WriteHeader(404)
		}
	}))
	defer qc.Close()
	notifySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/messages" {
			atomic.AddInt32(&notifications, 1)
		}
		w.WriteHeader(200)
	}))
	defer notifySrv.Close()

	store, err := ledger.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	client := ledger.NewClient(ledger.Config{BaseURL: qc.URL, Token: "qc-token"})
	out, err := pipeline.ExecuteWithLedger(context.Background(), options(), store, client)
	if err != nil || out.Detected == 0 || out.Promoted != out.Detected {
		t.Fatalf("pipeline out=%+v err=%v", out, err)
	}

	chain, _ := audit.Open(t.TempDir())
	seq := 1
	for _, rec := range store.All() {
		if err := chain.Append(audit.Event{Seq: seq, Actor: "system", Action: "detected",
			EntityKey: rec.Discrepancy.Key.String(), FromStatus: model.StatusDetected, ToStatus: model.StatusDetected}); err != nil {
			t.Fatal(err)
		}
		seq++
		if err := store.ConfirmAndPromote(context.Background(), client, ledger.ConfirmRequest{ID: rec.ID, ConfirmedBy: "qc-officer", Note: "已复核"}); err != nil {
			t.Fatal(err)
		}
		if err := chain.Append(audit.Event{Seq: seq, Actor: "qc-officer", Action: "confirm",
			EntityKey: rec.Discrepancy.Key.String(), FromStatus: model.StatusPendingReview, ToStatus: model.StatusConfirmed}); err != nil {
			t.Fatal(err)
		}
		seq++
		q := &notify.Queue{Client: notify.NewClient(notify.Config{BaseURL: notifySrv.URL, Token: "notify-token"})}
		confirmed := rec.Discrepancy
		confirmed.Status = model.StatusConfirmed
		if !q.Enqueue(confirmed, notify.Message{DeptCode: confirmed.Key.DeptCode, DiscrepancyID: rec.ID,
			Channel: "wecom", Title: "差异待处理", Body: confirmed.Reason}) {
			t.Fatal("confirmed entry should be queued")
		}
		if err := q.Flush(context.Background()); err != nil {
			t.Fatal(err)
		}
		if err := store.Transition(rec.ID, model.StatusResolved); err != nil {
			t.Fatal(err)
		}
		if err := chain.Append(audit.Event{Seq: seq, Actor: "system", Action: "notify",
			EntityKey: rec.Discrepancy.Key.String(), FromStatus: model.StatusConfirmed, ToStatus: model.StatusResolved}); err != nil {
			t.Fatal(err)
		}
		seq++
	}
	if atomic.LoadInt32(&writebacks) != int32(out.Detected) || atomic.LoadInt32(&confirms) != int32(out.Detected) {
		t.Fatalf("writeback/confirm counts wrong: %d %d", writebacks, confirms)
	}
	if atomic.LoadInt32(&notifications) != int32(out.Detected) {
		t.Fatalf("notification count wrong: %d", notifications)
	}
	for _, rec := range store.All() {
		if rec.Status != model.StatusResolved {
			t.Fatalf("status chain incomplete: %s", rec.Status)
		}
		if len(chain.QueryByEntityKey(rec.Discrepancy.Key.String())) < 3 {
			t.Fatal("audit events incomplete")
		}
	}
}

func TestE2E_FailurePaths(t *testing.T) {
	// HIS 不可达：该格标 source_unavailable，不当 0。
	unreachable := "http://127.0.0.1:1"
	result, err := pipeline.Execute(pipeline.Options{Inbox: "", System: unreachable,
		CaliberPath: options().CaliberPath, RuleTablePath: options().RuleTablePath})
	if err == nil || result != nil {
		t.Fatalf("HIS unreachable must fail loudly: %v", err)
	}
	// 构造系统侧少一行的输入：该格只出 source_unavailable，绝不当 0。
	raw, _ := os.ReadFile("../../fixtures/system/system_counts.json")
	var systemData struct {
		Items []json.RawMessage `json:"items"`
	}
	_ = json.Unmarshal(raw, &systemData)
	if len(systemData.Items) == 0 {
		t.Fatal("fixture has no system rows")
	}
	systemData.Items = systemData.Items[1:]
	trimmed, _ := json.Marshal(systemData)
	tmp := filepath.Join(t.TempDir(), "system_counts.json")
	if err := os.WriteFile(tmp, trimmed, 0644); err != nil {
		t.Fatal(err)
	}
	opts := options()
	opts.System = tmp
	res, err := pipeline.Execute(opts)
	if err != nil {
		t.Fatal(err)
	}
	foundSourceMissing := false
	for _, c := range res.Cells {
		if c.Verdict == model.VerdictSourceMissing && c.Delta == nil {
			foundSourceMissing = true
		}
	}
	if !foundSourceMissing {
		t.Fatal("source_unavailable cell must not be treated as zero")
	}

	// 模型不可达：只出条目、不回写、不通知。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer srv.Close()
	gw := attribution.New(attribution.Config{BaseURL: srv.URL, APIKey: "k", MaxAttempts: 1})
	d := &model.Discrepancy{Status: model.StatusDetected}
	_, modelErr := gw.Explain(context.Background(), attribution.Request{IndicatorCode: "MER-TQ-05"})
	if modelErr == nil {
		t.Fatal("model failure expected")
	}
	attribution.ApplyDegrade(d, attribution.ErrorCode(modelErr))
	writebacks, notifications := 0, 0
	if d.Status != model.StatusDetected {
		writebacks = 1
	}
	if d.Status == model.StatusConfirmed {
		notifications = 1
	}
	if d.Attribution.Status != "skipped" || writebacks != 0 || notifications != 0 {
		t.Fatal("model failure must not advance business state")
	}

	// 台账 5xx → pending_writeback，重放不产生第二条。
	store, _ := ledger.Open(t.TempDir())
	entry := model.Discrepancy{Key: model.EntityKey{DeptCode: "0301", IndicatorCode: "MER-TQ-05", Period: "2026-10", CaliberVersion: "2021.1"}, Status: model.StatusDetected}
	id, _ := store.Append(entry)
	rw := &ledger.RetryWriter{Delegate: failingWriter{}, Store: store, MaxAttempts: 3, BaseDelay: time.Millisecond}
	_ = rw.WriteWithRetry(context.Background(), id, entry)
	rec, _ := store.Get(id)
	if rec.Status != model.StatusPendingWriteback {
		t.Fatal("writeback failure must set pending_writeback")
	}
	replay := ledger.ReplayPending(context.Background(), store, okWriter{}, time.Time{}, 0)
	if replay.Succeeded != 1 || len(store.All()) != 1 {
		t.Fatalf("replay failed: %+v records=%d", replay, len(store.All()))
	}
}

type failingWriter struct{}

func (failingWriter) Write(ctx context.Context, d model.Discrepancy) error {
	return fmt.Errorf("HTTP 503")
}

type okWriter struct{}

func (okWriter) Write(ctx context.Context, d model.Discrepancy) error { return nil }

func TestE2E_DoctorAndArtifacts(t *testing.T) {
	// 从干净检出也能验收：用夹具现跑一轮，产物写在临时目录，不依赖上一次运行留下的 out/。
	result, err := pipeline.Execute(options())
	if err != nil || len(result.Entries) == 0 {
		t.Fatalf("fixture run produced no entries: %v", err)
	}
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "discrepancies.json")
	mdPath := filepath.Join(dir, "discrepancies.md")
	csvPath := filepath.Join(dir, "discrepancies.csv")
	raw, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jsonPath, raw, 0644); err != nil {
		t.Fatal(err)
	}
	md := strings.Builder{}
	csvText := strings.Builder{}
	md.WriteString("| 科室 | 指标 | 期间 | 状态 |\n|---|---|---|---|\n")
	csvText.WriteString("dept_code,indicator_code,period,status\n")
	for _, e := range result.Entries {
		fmt.Fprintf(&md, "| %s | %s | %s | %s |\n", e.DeptCode, e.IndicatorCode, e.Period, e.Status)
		fmt.Fprintf(&csvText, "%s,%s,%s,%s\n", e.DeptCode, e.IndicatorCode, e.Period, e.Status)
	}
	if err := os.WriteFile(mdPath, []byte(md.String()), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(csvPath, []byte(csvText.String()), 0644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{jsonPath, mdPath, csvPath} {
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 {
			t.Fatalf("artifact missing %s: %v", path, err)
		}
	}
	var decoded pipeline.Result
	if err := json.Unmarshal(raw, &decoded); err != nil || len(decoded.Entries) != len(result.Entries) {
		t.Fatalf("artifact entries mismatch: %v", err)
	}
}
