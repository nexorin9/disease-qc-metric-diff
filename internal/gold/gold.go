// Package gold 是金标准夹具的对拍执行器：逐例把夹具喂进真实主路径
// （取数适配层 → 配对判定 → 规则），再逐项核对期望结论。
//
// 纪律：
//   - 夹具的期望结论由官方原文决定（国卫办医函〔2021〕28号附件），探针载荷是构造值；
//   - 期望结论与实际结论不一致时，报告里给出「用例编号 + 差异字段」，不吞错；
//   - 对拍走的是生产同一条路径（pipeline.Execute），不存在只给测试用的旁路。
package gold

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
	"github.com/chaosforge/disease-qc-metric-diff/internal/pipeline"
)

// Label 是用例标签。
const (
	LabelPositive = "positive"
	LabelNegative = "negative"
)

// Expect 是用例的期望结论。字段为空表示该维度不参与断言。
type Expect struct {
	CellVerdict   string   `json:"cell_verdict"`
	EntryAnomaly  string   `json:"entry_anomaly"`
	Delta         *float64 `json:"delta"`
	RowErrorCode  string   `json:"row_error_code"`
	CiteIndicator string   `json:"cite_indicator"`
}

// KeyRef 指向用例关注的配对格子。
type KeyRef struct {
	DeptCode      string `json:"dept_code"`
	IndicatorCode string `json:"indicator_code"`
	Period        string `json:"period"`
}

// SourceRef 标注用例的语料出处。
type SourceRef struct {
	File    string `json:"file"`
	DocNo   string `json:"doc_no"`
	Locator string `json:"locator"`
	Excerpt string `json:"excerpt"`
	Note    string `json:"note"`
}

// Case 是一个金标准用例。
type Case struct {
	CaseID     string              `json:"case_id"`
	Family     string              `json:"family"`
	Label      string              `json:"label"`
	Intent     string              `json:"intent"`
	Key        KeyRef              `json:"key"`
	Expect     Expect              `json:"expect"`
	FilingRows []map[string]string `json:"filing_rows"`
	SystemRows []map[string]string `json:"system_rows"`
	Source     SourceRef           `json:"source"`
}

// ManifestEntry 是清单里的一条用例索引。
type ManifestEntry struct {
	CaseID     string `json:"case_id"`
	File       string `json:"file"`
	Family     string `json:"family"`
	Label      string `json:"label"`
	SourceFile string `json:"source_file"`
	DocNo      string `json:"doc_no"`
}

// Manifest 是金标准夹具清单。
type Manifest struct {
	Meta struct {
		Note        string `json:"note"`
		CorpusFile  string `json:"corpus_file"`
		CorpusDocNo string `json:"corpus_doc_no"`
		ExcerptFile string `json:"excerpt_file"`
		LabelSource string `json:"label_source"`
		ProbeSource string `json:"probe_source"`
	} `json:"meta"`
	Counts struct {
		Cases    int            `json:"cases"`
		Positive int            `json:"positive"`
		Negative int            `json:"negative"`
		Families map[string]int `json:"families"`
	} `json:"counts"`
	Cases []ManifestEntry `json:"cases"`
}

// Result 是单个用例的对拍结果。
type Result struct {
	CaseID   string   `json:"case_id"`
	Family   string   `json:"family"`
	Label    string   `json:"label"`
	Passed   bool     `json:"passed"`
	Failed   []string `json:"failed_fields,omitempty"`
	Expected Expect   `json:"expected"`
	Actual   Actual   `json:"actual"`
	Source   string   `json:"source"`
	DocNo    string   `json:"doc_no"`
	Locator  string   `json:"locator"`
}

// Actual 是实际跑出来的结论。
type Actual struct {
	CellVerdict   string   `json:"cell_verdict"`
	EntryAnomaly  string   `json:"entry_anomaly"`
	Delta         *float64 `json:"delta"`
	RowErrorCodes []string `json:"row_error_codes"`
	CiteIndicator string   `json:"cite_indicator"`
}

// Summary 是整批对拍的统计。
type Summary struct {
	Cases    int            `json:"cases"`
	Passed   int            `json:"passed"`
	Failed   int            `json:"failed"`
	Positive int            `json:"positive"`
	Negative int            `json:"negative"`
	Families map[string]int `json:"families"`
}

// Report 是整批对拍的报告。
type Report struct {
	Summary   Summary          `json:"summary"`
	Results   []Result         `json:"results"`
	RowErrors []model.RowError `json:"row_errors"`
}

// LoadManifest 读清单。
func LoadManifest(dir string) (*Manifest, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("读金标准清单: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("解析金标准清单: %w", err)
	}
	return &m, nil
}

// LoadCase 读单个用例文件。
func LoadCase(dir, file string) (*Case, error) {
	raw, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		return nil, fmt.Errorf("读用例 %s: %w", file, err)
	}
	var c Case
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("解析用例 %s: %w", file, err)
	}
	return &c, nil
}

// Options 是对拍运行的参数。
type Options struct {
	// Dir 是金标准夹具目录（内含 manifest.json 与 cases/）。
	Dir string
	// CaliberPath / RuleTablePath 与生产同一条路径的字典与阈值表。
	CaliberPath   string
	RuleTablePath string
}

// Run 跑整批对拍。
func Run(opts Options) (*Report, error) {
	man, err := LoadManifest(opts.Dir)
	if err != nil {
		return nil, err
	}
	rep := &Report{Results: []Result{}}
	for _, entry := range man.Cases {
		c, err := LoadCase(opts.Dir, entry.File)
		if err != nil {
			return nil, err
		}
		res, err := runCase(c, opts)
		if err != nil {
			return nil, fmt.Errorf("用例 %s 执行失败: %w", c.CaseID, err)
		}
		rep.Results = append(rep.Results, *res)
	}
	rep.Summary = summarize(rep.Results)
	return rep, nil
}

// runCase 跑一个用例：把探针写成真实文件，喂给主路径。
func runCase(c *Case, opts Options) (*Result, error) {
	tmp, err := os.MkdirTemp("", "qcdiff-gold-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	filingDir := filepath.Join(tmp, "filing")
	if err := os.MkdirAll(filingDir, 0o755); err != nil {
		return nil, err
	}
	systemDir := filepath.Join(tmp, "system")
	if err := os.MkdirAll(systemDir, 0o755); err != nil {
		return nil, err
	}
	filingPath := filepath.Join(filingDir, "filing.csv")
	if err := writeCSV(filingPath, c.FilingRows); err != nil {
		return nil, err
	}
	systemPath := filepath.Join(systemDir, "system.json")
	if err := writeSystemJSON(systemPath, c.SystemRows); err != nil {
		return nil, err
	}

	run, err := pipeline.Execute(pipeline.Options{
		Inbox:         filingDir,
		System:        systemPath,
		CaliberPath:   opts.CaliberPath,
		RuleTablePath: opts.RuleTablePath,
	})
	if err != nil {
		return nil, err
	}

	actual := Actual{RowErrorCodes: []string{}}
	for _, r := range run.RowErrors {
		actual.RowErrorCodes = append(actual.RowErrorCodes, r.Code)
	}
	key := model.Key{DeptCode: c.Key.DeptCode, IndicatorCode: c.Key.IndicatorCode, Period: c.Key.Period}
	for _, cell := range run.Cells {
		if cell.Key != key {
			continue
		}
		actual.CellVerdict = string(cell.Verdict)
		actual.Delta = cell.Delta
		for _, b := range cell.Basis {
			if b.IndicatorCode != "" {
				actual.CiteIndicator = b.IndicatorCode
				break
			}
		}
	}
	for _, e := range run.Entries {
		if e.Key != key {
			continue
		}
		actual.EntryAnomaly = e.AnomalyKind
		if actual.CiteIndicator == "" {
			for _, b := range e.Basis {
				if b.IndicatorCode != "" {
					actual.CiteIndicator = b.IndicatorCode
					break
				}
			}
		}
	}

	res := &Result{
		CaseID:   c.CaseID,
		Family:   c.Family,
		Label:    c.Label,
		Expected: c.Expect,
		Actual:   actual,
		Source:   c.Source.File,
		DocNo:    c.Source.DocNo,
		Locator:  c.Source.Locator,
	}
	res.Failed = compare(c.Expect, actual)
	res.Passed = len(res.Failed) == 0
	return res, nil
}

// compare 逐字段核对期望与实际，返回差异字段列表。
func compare(exp Expect, act Actual) []string {
	var failed []string
	if exp.CellVerdict != "" && exp.CellVerdict != act.CellVerdict {
		failed = append(failed, fmt.Sprintf("cell_verdict: 期望 %s，实际 %s", exp.CellVerdict, orNone(act.CellVerdict)))
	}
	if exp.EntryAnomaly != "" && exp.EntryAnomaly != act.EntryAnomaly {
		failed = append(failed, fmt.Sprintf("entry_anomaly: 期望 %s，实际 %s", exp.EntryAnomaly, orNone(act.EntryAnomaly)))
	}
	if exp.Delta != nil {
		if act.Delta == nil {
			failed = append(failed, fmt.Sprintf("delta: 期望 %v，实际 无", *exp.Delta))
		} else if *act.Delta != *exp.Delta {
			failed = append(failed, fmt.Sprintf("delta: 期望 %v，实际 %v", *exp.Delta, *act.Delta))
		}
	}
	if exp.RowErrorCode != "" {
		found := false
		for _, c := range act.RowErrorCodes {
			if c == exp.RowErrorCode {
				found = true
				break
			}
		}
		if !found {
			failed = append(failed, fmt.Sprintf("row_error_code: 期望 %s，实际 %s", exp.RowErrorCode, strings.Join(act.RowErrorCodes, "/")))
		}
	}
	if exp.CiteIndicator != "" && exp.CiteIndicator != act.CiteIndicator {
		failed = append(failed, fmt.Sprintf("cite_indicator: 期望 %s，实际 %s", exp.CiteIndicator, orNone(act.CiteIndicator)))
	}
	return failed
}

// orNone 空值显示。
func orNone(s string) string {
	if s == "" {
		return "（无）"
	}
	return s
}

// summarize 统计整批结果。
func summarize(results []Result) Summary {
	s := Summary{Families: map[string]int{}}
	for _, r := range results {
		s.Cases++
		s.Families[r.Family]++
		if r.Label == LabelNegative {
			s.Negative++
		} else {
			s.Positive++
		}
		if r.Passed {
			s.Passed++
		} else {
			s.Failed++
		}
	}
	return s
}

// writeCSV 把探针行写成 CSV（英文列名，与生产契约一致）。
func writeCSV(path string, rows []map[string]string) error {
	cols := []string{
		"indicator_code", "dept_code", "period", "caliber_version",
		"numerator", "denominator", "caliber_note",
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write(cols); err != nil {
		return err
	}
	for _, r := range rows {
		rec := make([]string, len(cols))
		for i, c := range cols {
			rec[i] = r[c]
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// writeSystemJSON 把探针行写成系统侧 JSON（items 形态，与 HIS 响应一致）。
func writeSystemJSON(path string, rows []map[string]string) error {
	items := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		item := map[string]any{}
		for k, v := range r {
			if k == "case_codes" {
				continue
			}
			item[k] = v
		}
		items = append(items, item)
	}
	raw, err := json.MarshalIndent(map[string]any{"items": items}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

// SortResults 按用例编号排序，便于逐条比对。
func SortResults(results []Result) {
	sort.Slice(results, func(i, j int) bool { return results[i].CaseID < results[j].CaseID })
}

// FamilyNames 返回按名称排序的用例族名，保证同一份夹具的回显顺序稳定可复现。
func FamilyNames(families map[string]int) []string {
	names := make([]string, 0, len(families))
	for name := range families {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
