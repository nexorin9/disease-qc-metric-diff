package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

func testDiscrepancy() model.Discrepancy {
	return model.Discrepancy{
		Key:    model.EntityKey{DeptCode: "0301", IndicatorCode: "MER-TQ-05", Period: "2026-08", CaliberVersion: "2021.1"},
		Status: model.StatusDetected, AnomalyKind: model.AnomalyCaliberMismatch,
		Attribution: model.Attribution{Status: "ok"},
	}
}

func TestLedger_Idempotent_NoDup(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	id1, _ := s.Append(testDiscrepancy())
	id2, _ := s.Append(testDiscrepancy())
	if id1 != id2 || len(s.All()) != 1 {
		t.Fatalf("idempotency failed: %s %s %d", id1, id2, len(s.All()))
	}
}

func TestLedger_IllegalTransition_Rejected(t *testing.T) {
	s, _ := Open(t.TempDir())
	id, _ := s.Append(testDiscrepancy())
	_ = s.Transition(id, model.StatusPendingReview)
	_ = s.Transition(id, model.StatusConfirmed)
	err := s.Transition(id, model.StatusDetected)
	if !errors.Is(err, model.ErrIllegalTransition) {
		t.Fatalf("illegal transition not rejected: %v", err)
	}
}

func TestLedger_Recover_AfterCrash(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	_, _ = s.Append(testDiscrepancy())
	f, _ := os.OpenFile(filepath.Join(dir, "ledger.jsonl"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	_, _ = f.WriteString(`{"id":"half","status":`)
	f.Close()
	recovered, err := RecoverFrom(dir)
	if err != nil || len(recovered.All()) != 1 {
		t.Fatalf("recovery failed: %d %v", len(recovered.All()), err)
	}
}

type fakeWriter struct {
	calls int
	err   error
}

func (f *fakeWriter) Write(ctx context.Context, d model.Discrepancy) error {
	f.calls++
	return f.err
}

func TestLedger_Writeback_Contract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/metric-discrepancies" || r.Header.Get("Authorization") != "Bearer qc-token" {
			t.Errorf("path/header: %s %v", r.URL.Path, r.Header)
		}
		expected := IdempotencyKey(testDiscrepancy().Key)
		if r.Header.Get("Idempotency-Key") != expected {
			t.Errorf("idempotency key: %s != %s", r.Header.Get("Idempotency-Key"), expected)
		}
		var body WritebackBody
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Status != model.StatusPendingReview || body.AnomalyKind != model.AnomalyCaliberMismatch || body.DeptCode != "0301" {
			t.Errorf("body wrong: %+v", body)
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	c := NewClient(Config{BaseURL: srv.URL, Token: "qc-token"})
	if err := c.Write(context.Background(), testDiscrepancy()); err != nil {
		t.Fatal(err)
	}
}

func TestLedger_Confirm_Contract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/confirm") {
			t.Errorf("path %s", r.URL.Path)
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["confirmed_by"] != "nurse-01" || body["note"] == "" {
			t.Errorf("body %v", body)
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	c := NewClient(Config{BaseURL: srv.URL, Token: "qc-token"})
	s, _ := Open(t.TempDir())
	id, _ := s.Append(testDiscrepancy())
	_ = s.Transition(id, model.StatusPendingReview)
	if err := s.ConfirmAndPromote(context.Background(), c, ConfirmRequest{ID: id, ConfirmedBy: "nurse-01", Note: "已复核"}); err != nil {
		t.Fatal(err)
	}
	rec, _ := s.Get(id)
	if rec.Status != model.StatusConfirmed {
		t.Fatalf("status %s", rec.Status)
	}
}

func TestLedger_Writeback_RetryExhausted_PendingWriteback(t *testing.T) {
	s, _ := Open(t.TempDir())
	id, _ := s.Append(testDiscrepancy())
	fw := &fakeWriter{err: fmt.Errorf("HTTP 503 server error")}
	rw := &RetryWriter{Delegate: fw, Store: s, MaxAttempts: 3, BaseDelay: time.Millisecond}
	if err := rw.WriteWithRetry(context.Background(), id, testDiscrepancy()); err == nil || fw.calls != 3 {
		t.Fatalf("retry failed: %v calls=%d", err, fw.calls)
	}
	rec, _ := s.Get(id)
	if rec.Status != model.StatusPendingWriteback {
		t.Fatalf("status %s", rec.Status)
	}
	fw2 := &fakeWriter{}
	result := ReplayPending(context.Background(), s, fw2, time.Time{}, 0)
	if result.Succeeded != 1 || len(s.All()) != 1 {
		t.Fatalf("replay wrong: %+v %d", result, len(s.All()))
	}
}

func TestLedger_Replay_NoDuplicate(t *testing.T) {
	s, _ := Open(t.TempDir())
	id, _ := s.Append(testDiscrepancy())
	_ = s.Transition(id, model.StatusPendingWriteback)
	for i := 0; i < 2; i++ {
		ReplayPending(context.Background(), s, &fakeWriter{}, time.Time{}, 0)
	}
	if len(s.All()) != 1 {
		t.Fatalf("duplicate records: %d", len(s.All()))
	}
}

func TestLedger_Recovery_NoLoss(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	d := testDiscrepancy()
	id, _ := s.Append(d)
	_ = s.Checkpoint()
	s2, err := RecoverFrom(dir)
	if err != nil || len(s2.All()) != 1 {
		t.Fatalf("recovery loss: %d %v", len(s2.All()), err)
	}
	rec, _ := s2.Get(id)
	if rec.ID != IdempotencyKey(d.Key) {
		t.Fatal("idempotency key changed after recovery")
	}
}
