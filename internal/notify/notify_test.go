package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

func confirmedEntry() model.Discrepancy {
	return model.Discrepancy{Status: model.StatusConfirmed, Key: model.EntityKey{DeptCode: "0301", IndicatorCode: "MER-TQ-05", Period: "2026-08", CaliberVersion: "2021.1"}}
}

func testMessage() Message {
	return Message{DeptCode: "0301", DiscrepancyID: "d1", Channel: "wecom", Title: "差异待处理", Body: "请核对 MER-TQ-05"}
}

func TestNotify_OnlyConfirmed_Queued(t *testing.T) {
	q := &Queue{Capacity: 2}
	d := confirmedEntry()
	d.Status = model.StatusDetected
	if q.Enqueue(d, testMessage()) {
		t.Fatal("detected entry must not be queued")
	}
	if !q.Enqueue(confirmedEntry(), testMessage()) || len(q.Items) != 1 {
		t.Fatal("confirmed entry should be queued")
	}
}

func TestNotify_QueueFull_Dropped(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(200)
	}))
	defer srv.Close()
	q := &Queue{Capacity: 1, Client: NewClient(Config{BaseURL: srv.URL, Token: "t"})}
	q.Enqueue(confirmedEntry(), testMessage())
	q.Enqueue(confirmedEntry(), testMessage())
	if q.Metrics.DroppedTotal != 1 {
		t.Fatal("dropped counter missing")
	}
	if err := q.Flush(context.Background()); err != nil || atomic.LoadInt32(&calls) != 1 || q.Metrics.SentTotal != 1 {
		t.Fatalf("flush wrong: %v calls=%d metrics=%+v", err, calls, q.Metrics)
	}
	if q.Snapshot().QueueLength != 0 {
		t.Fatal("queue should be drained")
	}
}

func TestNotify_Contract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/messages" || r.Header.Get("Authorization") != "Bearer notify-token" {
			t.Errorf("path/header %s %v", r.URL.Path, r.Header)
		}
		var body Message
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.DeptCode != "0301" || body.DiscrepancyID != "d1" || body.Channel != "wecom" || body.Title == "" || body.Body == "" {
			t.Errorf("body %+v", body)
		}
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()
	c := NewClient(Config{BaseURL: srv.URL, Token: "notify-token"})
	if err := c.Send(context.Background(), testMessage()); err != nil {
		t.Fatal(err)
	}
}
