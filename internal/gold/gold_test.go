package gold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	goldDir     = "../../fixtures/gold"
	caliberPath = "../../data/caliber_dictionary.yaml"
	rulePath    = "../../data/rule_table.yaml"
	corpusFile  = "domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf"
	corpusDocNo = "国卫办医函〔2021〕28号附件"
)

// TestGold_AllCasesPass 是金标准门禁：逐例把夹具喂进真实主路径，
// 结论与期望不一致就报出「用例编号 + 差异字段」。
func TestGold_AllCasesPass(t *testing.T) {
	rep, err := Run(Options{Dir: goldDir, CaliberPath: caliberPath, RuleTablePath: rulePath})
	if err != nil {
		t.Fatalf("跑金标准对拍失败: %v", err)
	}
	for _, r := range rep.Results {
		if r.Passed {
			continue
		}
		t.Errorf("用例 %s（%s）未通过，差异字段: %s", r.CaseID, r.Family, strings.Join(r.Failed, "；"))
	}
	if rep.Summary.Failed != 0 {
		t.Fatalf("金标准未通过用例数 = %d", rep.Summary.Failed)
	}
	if rep.Summary.Passed != rep.Summary.Cases {
		t.Fatalf("通过 %d / %d", rep.Summary.Passed, rep.Summary.Cases)
	}
}

// TestGold_CaseAndNegativeCounts 校验夹具规模与负样本比例。
func TestGold_CaseAndNegativeCounts(t *testing.T) {
	rep, err := Run(Options{Dir: goldDir, CaliberPath: caliberPath, RuleTablePath: rulePath})
	if err != nil {
		t.Fatalf("跑金标准对拍失败: %v", err)
	}
	if rep.Summary.Cases < 50 {
		t.Fatalf("金标准用例数 = %d，少于 50 例", rep.Summary.Cases)
	}
	if rep.Summary.Negative < 20 {
		t.Fatalf("负样本数 = %d，少于 20 例", rep.Summary.Negative)
	}
}

// TestGold_EveryCaseTracesToCorpus 校验每例都标注了语料来源文件与文号。
func TestGold_EveryCaseTracesToCorpus(t *testing.T) {
	man, err := LoadManifest(goldDir)
	if err != nil {
		t.Fatalf("读清单失败: %v", err)
	}
	if len(man.Cases) != man.Counts.Cases {
		t.Fatalf("清单条数 %d 与计数 %d 不一致", len(man.Cases), man.Counts.Cases)
	}
	for _, entry := range man.Cases {
		if entry.SourceFile != corpusFile {
			t.Errorf("用例 %s 的来源文件 = %q，应指向语料 PDF", entry.CaseID, entry.SourceFile)
		}
		if entry.DocNo != corpusDocNo {
			t.Errorf("用例 %s 的文号 = %q，应为 %s", entry.CaseID, entry.DocNo, corpusDocNo)
		}
		c, err := LoadCase(goldDir, entry.File)
		if err != nil {
			t.Fatalf("读用例失败: %v", err)
		}
		if c.Source.Excerpt == "" || c.Source.Locator == "" {
			t.Errorf("用例 %s 缺原文摘录或定位", c.CaseID)
		}
		if c.Label != LabelPositive && c.Label != LabelNegative {
			t.Errorf("用例 %s 的标签 = %q", c.CaseID, c.Label)
		}
		if !strings.HasPrefix(c.Source.File, "domain/") {
			t.Errorf("用例 %s 的来源文件应指向 domain/ 语料层: %q", c.CaseID, c.Source.File)
		}
	}
}

// TestGold_CaseFilesExist 校验清单里每条用例文件都在盘上。
func TestGold_CaseFilesExist(t *testing.T) {
	man, err := LoadManifest(goldDir)
	if err != nil {
		t.Fatalf("读清单失败: %v", err)
	}
	for _, entry := range man.Cases {
		if _, err := os.Stat(filepath.Join(goldDir, entry.File)); err != nil {
			t.Errorf("用例文件缺失: %s（%v）", entry.File, err)
		}
	}
}
