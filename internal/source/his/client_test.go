package his

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

const hisBody = `{"items":[{"indicator_code":"MER-TQ-05","numerator":88,"denominator":100,"caliber_version":"2021.1","caliber_note":"同期出院手术患者病历总数","case_codes":{"I21":3},"stats_window":{"from":"2026-08-01","to":"2026-08-31"}}]}`

func TestHis_Contract_BearerAndQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/quality-statistics" {
			t.Errorf("path %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("period") != "2026-08" || q.Get("dept_code") != "0301" || q.Get("indicator_code") != "MER-TQ-05" {
			t.Errorf("query %v", q)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" || r.Header.Get("Accept") != "application/json" {
			t.Errorf("headers %v", r.Header)
		}
		fmt.Fprint(w, hisBody)
	}))
	defer srv.Close()
	c := NewClient(Config{BaseURL: srv.URL, Token: "test-token"})
	rows, err := c.Fetch(context.Background(), "2026-08", "0301", "MER-TQ-05")
	if err != nil || len(rows) != 1 || rows[0].Numerator != 88 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	if c.Metrics.Targets != 1 {
		t.Fatalf("metrics %+v", c.Metrics)
	}
}

func TestHis_RetryOn5xx(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(500)
	}))
	defer srv.Close()
	c := NewClient(Config{BaseURL: srv.URL, Token: "t", BaseDelay: time.Millisecond, MaxAttempts: 3})
	_, err := c.Fetch(context.Background(), "2026-08", "0301", "X")
	if ErrorCode(err) != ErrServer || atomic.LoadInt32(&calls) != 3 {
		t.Fatalf("code=%s calls=%d", ErrorCode(err), calls)
	}
}

func TestHis_Timeout_ErrorCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		fmt.Fprint(w, hisBody)
	}))
	defer srv.Close()
	c := NewClient(Config{BaseURL: srv.URL, Token: "t", Timeout: 5 * time.Millisecond, MaxAttempts: 1})
	_, err := c.Fetch(context.Background(), "2026-08", "0301", "X")
	if ErrorCode(err) != ErrTimeout {
		t.Fatalf("expected timeout, got %v", err)
	}
}

func TestHis_429NoRetryAndFieldErrors(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(429)
	}))
	defer srv.Close()
	c := NewClient(Config{BaseURL: srv.URL, Token: "t", MaxAttempts: 3})
	_, err := c.Fetch(context.Background(), "2026-08", "0301", "X")
	if ErrorCode(err) != ErrRateLimited || atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("429 should not retry: %s %d", ErrorCode(err), calls)
	}
	if _, err := ParseResponse([]byte(`{"items":[{"indicator_code":"X"}]}`), "2026-08", "0301"); ErrorCode(err) != "field_missing" {
		t.Fatalf("field error expected: %v", err)
	}
	if !strings.Contains(QueryURL("http://x/", "2026-08", "0301", "X"), "dept_code=0301") {
		t.Fatal("query URL wrong")
	}
	_ = model.SystemRow{}
}
