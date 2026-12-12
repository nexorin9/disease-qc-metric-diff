package pipeline

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/ledger"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

type stubWriter struct{ err error }

func (s stubWriter) Write(ctx context.Context, d model.Discrepancy) error { return s.err }

func integrationOptions() Options {
	return Options{Inbox: "../../fixtures/inbox", System: "../../fixtures/system/system_counts.json",
		CaliberPath: caliberPath, RuleTablePath: rulePath}
}

func TestPipeline_Promote_AfterWritebackSuccess(t *testing.T) {
	store, err := ledger.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	out, err := ExecuteWithLedger(context.Background(), integrationOptions(), store, stubWriter{})
	if err != nil || out.Detected == 0 || out.Promoted != out.Detected {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	for _, rec := range store.All() {
		if rec.Status != model.StatusPendingReview {
			t.Fatalf("status %s", rec.Status)
		}
	}
}

func TestPipeline_NoPromote_OnWritebackFailure(t *testing.T) {
	store, err := ledger.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	out, err := ExecuteWithLedger(context.Background(), integrationOptions(), store, stubWriter{err: errors.New("HTTP 500")})
	if err != nil || out.Failed == 0 || out.Promoted != 0 {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	found := false
	for _, rec := range store.All() {
		if rec.Status != model.StatusDetected {
			t.Fatalf("failure must keep detected: %s", rec.Status)
		}
		if rec.LastError != "" {
			found = true
		}
	}
	if !found {
		t.Fatal("failure reason must be recorded")
	}
	_ = time.Now()
}
