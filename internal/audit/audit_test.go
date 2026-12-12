package audit

import (
	"testing"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

func TestAudit_AppendOnly(t *testing.T) {
	c, _ := Open(t.TempDir())
	e := Event{Seq: 1, Actor: "system", Action: "detected", EntityKey: "0301|MER-TQ-05|2026-08|2021.1", ToStatus: model.StatusDetected}
	if err := c.Append(e); err != nil {
		t.Fatal(err)
	}
	if err := c.Append(e); err == nil {
		t.Fatal("duplicate seq must be rejected")
	}
	if len(c.All()) != 1 {
		t.Fatal("append-only chain modified")
	}
}

func TestAudit_Query_ByEntityKey(t *testing.T) {
	c, _ := Open(t.TempDir())
	key := "0301|MER-TQ-05|2026-08|2021.1"
	steps := []struct {
		seq    int
		action string
		from   string
		to     string
	}{
		{1, "detected", "", model.StatusDetected},
		{2, "writeback", model.StatusDetected, model.StatusPendingReview},
		{3, "confirm", model.StatusPendingReview, model.StatusConfirmed},
		{4, "notify", model.StatusConfirmed, model.StatusResolved},
	}
	for _, s := range steps {
		if err := c.Append(Event{Seq: s.seq, Actor: "qc-officer", Action: s.action, EntityKey: key, FromStatus: s.from, ToStatus: s.to}); err != nil {
			t.Fatal(err)
		}
	}
	got := c.QueryByEntityKey(key)
	if len(got) != 4 || got[0].Action != "detected" || got[3].Action != "notify" {
		t.Fatalf("query failed: %+v", got)
	}
	summary := &Summary{RunID: "r1", StartedAt: time.Now().Add(-time.Second)}
	summary.Finish()
	if summary.DurationMS < 900 {
		t.Fatal("summary duration wrong")
	}
}
