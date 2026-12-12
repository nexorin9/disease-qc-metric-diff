package pipeline

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

const (
	caliberPath = "../../data/caliber_dictionary.yaml"
	rulePath    = "../../data/rule_table.yaml"
)

// TestExecute_SampleFixtures 跑真实样例：投递目录 + 系统侧导出文件。
//
// 这是主路径的端到端回归：读真实 xlsx 报送表 → 逐格配对 → 口径判定 → 规则 → 条目。
func TestExecute_SampleFixtures(t *testing.T) {
	res, err := Execute(Options{
		Inbox:         "../../fixtures/inbox",
		System:        "../../fixtures/system/system_counts.json",
		CaliberPath:   caliberPath,
		RuleTablePath: rulePath,
	})
	if err != nil {
		t.Fatalf("跑样例失败: %v", err)
	}
	if res.Summary.Cells == 0 {
		t.Fatal("应配出格子")
	}
	if res.Summary.CellsOK == 0 {
		t.Fatal("应至少有一格口径一致可求差")
	}
	if res.Summary.Continuous == 0 {
		t.Fatal("样例里应至少有一条持续偏离")
	}
	if res.Summary.Missing == 0 {
		t.Fatal("样例里应至少有一条缺报")
	}
	verdicts := map[model.Verdict]int{}
	for _, c := range res.Cells {
		verdicts[c.Verdict]++
	}
	if verdicts[model.VerdictCaliberScopeViolation] == 0 {
		t.Fatal("样例里应至少有一格口径不符被拒")
	}
	if verdicts[model.VerdictCaliberVersionMismatch] == 0 {
		t.Fatal("样例里应至少有一格口径版本不一致被拒")
	}
	for _, e := range res.Entries {
		if e.Verdict == model.VerdictOK && e.Delta == nil {
			t.Fatalf("可求差的条目必须有差值: %+v", e)
		}
		if e.Verdict != model.VerdictOK && e.Delta != nil {
			t.Fatalf("被拒 / 缺报 / 未取到的条目不应有差值: %+v", e)
		}
	}
}

// TestExecute_PeriodFilter 校验期间过滤只跑指定期间。
func TestExecute_PeriodFilter(t *testing.T) {
	res, err := Execute(Options{
		Inbox:         "../../fixtures/inbox",
		System:        "../../fixtures/system/system_counts.json",
		Period:        "2026-10",
		CaliberPath:   caliberPath,
		RuleTablePath: rulePath,
	})
	if err != nil {
		t.Fatalf("跑样例失败: %v", err)
	}
	for _, c := range res.Cells {
		if c.Period != "2026-10" {
			t.Fatalf("期间过滤失效，混入 %s", c.Period)
		}
	}
}

// TestExecute_MissingConfig 校验缺配置时报错（不是静默跑空）。
func TestExecute_MissingConfig(t *testing.T) {
	if _, err := Execute(Options{Inbox: "../../fixtures/inbox"}); err == nil {
		t.Fatal("缺口径字典路径应报错")
	}
	if _, err := Execute(Options{Inbox: "../../fixtures/inbox", CaliberPath: caliberPath}); err == nil {
		t.Fatal("缺阈值表路径应报错")
	}
	if _, err := Execute(Options{
		Inbox:         filepath.Join(t.TempDir(), "nope"),
		CaliberPath:   caliberPath,
		RuleTablePath: rulePath,
	}); err == nil {
		t.Fatal("投递目录不存在应报错")
	}
}

// TestExecute_UnsupportedFormInInbox 校验投递目录里看不懂的文件被报告而不是静默跳过。
func TestExecute_UnsupportedFormInInbox(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.doc"), []byte("x"), 0o644); err != nil {
		t.Fatalf("写夹具失败: %v", err)
	}
	res, err := Execute(Options{
		Inbox:         dir,
		CaliberPath:   caliberPath,
		RuleTablePath: rulePath,
	})
	if err != nil {
		t.Fatalf("跑样例失败: %v", err)
	}
	if len(res.RowErrors) != 1 || res.RowErrors[0].Code != model.ErrUnsupportedForm {
		t.Fatalf("不支持的形态应进错误报告: %+v", res.RowErrors)
	}
}
