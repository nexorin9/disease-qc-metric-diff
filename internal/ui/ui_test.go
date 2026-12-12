package ui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
	"github.com/chaosforge/disease-qc-metric-diff/internal/notify"
)

func entry(dept, indicator, period, anomaly, status string, delta float64) model.Entry {
	return model.Entry{Key: model.Key{DeptCode: dept, IndicatorCode: indicator, Period: period},
		CaliberVersion: "2021.1", AnomalyKind: anomaly, Status: status, Delta: &delta}
}

func TestUI_TokensAndComponents(t *testing.T) {
	if HasDuplicateTokenKeys(Tokens()) {
		t.Fatal("duplicate token keys")
	}
	for _, state := range []string{"default", "hover", "active", "disabled", "loading"} {
		if !strings.Contains(Button("刷新", "secondary", state), "is-"+state) {
			t.Fatal("component state missing: " + state)
		}
	}
	if !strings.Contains(TextField("本期", "period", "2026-10", "error", "格式错"), "field-hint") {
		t.Fatal("field error hint missing")
	}
	if !strings.Contains(TableHeader([]string{"科室"}), "<th>") {
		t.Fatal("table header missing")
	}
}

func TestUI_Layout_Constructs(t *testing.T) {
	for _, width := range []int{1280, 768} {
		layout := NewLayout(width, NavItems)
		html := layout.Render()
		if !strings.Contains(html, "workbench") || !strings.Contains(html, "page-header") {
			t.Fatalf("layout at %d missing regions", width)
		}
	}
}

func TestUI_Nav_Switches(t *testing.T) {
	layout := NewLayout(1280, NavItems)
	if layout.Current != NavItems[0] || !layout.SwitchNav(string(ViewNotify)) || layout.Current != string(ViewNotify) {
		t.Fatal("nav switch failed")
	}
	if layout.SwitchNav("不存在的视图") {
		t.Fatal("unknown nav item must be rejected")
	}
}

func TestUI_Views_Render(t *testing.T) {
	entries := []model.Entry{
		entry("0301", "MER-TQ-05", "2026-10", "continuous_deviation", "detected", 2),
		entry("0302", "MER-TQ-05", "2026-10", "caliber_mismatch", "detected", 0),
	}
	for _, view := range []ViewName{ViewPending, ViewContinuous, ViewCaliber, ViewNotify} {
		html := RenderView(LoadView(view, entries, metrics()))
		if html == "" {
			t.Fatalf("view %s empty", view)
		}
	}
	if !strings.Contains(RenderView(LoadView(ViewNotify, entries, metrics())), "已发 2") {
		t.Fatal("notify metrics not shown")
	}
}

func metrics() notify.Metrics { return notify.Metrics{SentTotal: 2} }

func TestUI_EmptyState_Shown(t *testing.T) {
	html := RenderView(LoadView(ViewCaliber, nil, notify.Metrics{}))
	if !strings.Contains(html, "口径字典") || !strings.Contains(html, "empty") {
		t.Fatal("empty state missing business hint")
	}
}

type fakeConfirm struct {
	calls int
	err   error
}

func (f *fakeConfirm) Confirm(ctx context.Context, id, by, note string) error {
	f.calls++
	return f.err
}

type fakeNotify struct{ calls int }

func (f *fakeNotify) Send(ctx context.Context, body string) error { f.calls++; return nil }

func TestUI_Confirm_CallsConfirmAPI(t *testing.T) {
	confirm, notify := &fakeConfirm{}, &fakeNotify{}
	result := ConfirmAction(context.Background(), "id-1", confirm, notify, "请核对")
	if !result.Confirmed || !result.Notified || confirm.calls != 1 || notify.calls != 1 {
		t.Fatalf("confirm action failed: %+v", result)
	}
}

func TestUI_NoNotifyBeforeConfirm(t *testing.T) {
	confirm, notify := &fakeConfirm{err: errors.New("HTTP 500")}, &fakeNotify{}
	result := ConfirmAction(context.Background(), "id-1", confirm, notify, "请核对")
	if result.Confirmed || notify.calls != 0 {
		t.Fatal("notification must wait for confirmed")
	}
}

func TestUI_AttributionMissing_NotBlank(t *testing.T) {
	html := RenderDetail(DetailViewModel{Entry: entry("0301", "MER-TQ-05", "2026-10", "caliber_mismatch", "detected", 0)})
	if !strings.Contains(html, "归因未生成") {
		t.Fatal("missing attribution must be explicit")
	}
}

func TestUI_Confirm_Blocks_Action(t *testing.T) {
	if !(ConfirmGuard{Confirmed: false}).Block() || (ConfirmGuard{Confirmed: true}).Block() {
		t.Fatal("confirm guard wrong")
	}
	if !strings.Contains(ConfirmDialog("忽略", "说明"), "<dialog") {
		t.Fatal("confirm dialog missing")
	}
}

func TestUI_Responsive_Breakpoints(t *testing.T) {
	if BreakpointFor(768) != BreakpointNarrow || BreakpointFor(1280) != BreakpointWide {
		t.Fatal("breakpoints wrong")
	}
	wb := NewWorkbench(768, 3)
	wb = &Workbench{Layout: ResponsiveLayout(768, wb.Layout), State: wb.State}
	if !wb.Layout.SidebarCollapsed() || wb.State.Badge() != "3" {
		t.Fatal("narrow layout or badge failed")
	}
}

func TestUI_Filter_CombinesConditions(t *testing.T) {
	entries := []model.Entry{
		entry("0301", "MER-TQ-05", "2026-10", "continuous_deviation", "detected", 2),
		entry("0302", "MER-TQ-05", "2026-10", "continuous_deviation", "detected", 2),
		entry("0301", "MER-TQ-03", "2026-10", "continuous_deviation", "detected", 2),
	}
	f := Filter{Dept: "0301", Indicator: "MER-TQ-05", Period: "2026-10"}
	got := f.Apply(entries)
	if len(got) != 1 {
		t.Fatalf("combined filter failed: %d", len(got))
	}
	if len(Sort(entries, SortByDelta)) != 3 || len(GroupByDept(entries)) != 2 {
		t.Fatal("sort/group failed")
	}
}

func TestUI_Filter_MatchesExportParams(t *testing.T) {
	f := Filter{Dept: "0301", Indicator: "MER-TQ-05", Anomaly: "caliber_mismatch", Status: "detected", Period: "2026-10"}
	q := f.ExportParams()
	if FilterFromQuery(q) != f {
		t.Fatalf("export params mismatch: %v", q)
	}
}

func TestUI_Perf_LargeList(t *testing.T) {
	entries := make([]model.Entry, 10000)
	for i := range entries {
		entries[i] = entry("0301", "MER-TQ-05", "2026-10", "continuous_deviation", "detected", float64(i%100))
	}
	start := time.Now()
	page, pages := Paginate(Sort(entries, SortByDelta), 1, 50)
	if len(page) != 50 || pages != 200 {
		t.Fatalf("pagination wrong: %d %d", len(page), pages)
	}
	if time.Since(start) > time.Second {
		t.Fatal("large list filtering too slow")
	}
}

func TestUI_ServerServesAssetsAndState(t *testing.T) {
	srv := httptest.NewServer(NewServer(nil).Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("index failed: %v", err)
	}
	resp.Body.Close()
	resp, err = http.Get(srv.URL + "/api/state")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("state failed: %v", err)
	}
	resp.Body.Close()
	resp, err = http.Get(srv.URL + "/assets/tokens.css")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("tokens failed: %v", err)
	}
	resp.Body.Close()
}
