// Package pipeline 是主路径的集成层：取数 → 配对判定 → 规则 → 差异条目。
//
// CLI 的 run 子命令与金标准夹具对拍都走这一条路径，保证「测的就是跑的」。
package pipeline

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
	"github.com/chaosforge/disease-qc-metric-diff/internal/ingest"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
	"github.com/chaosforge/disease-qc-metric-diff/internal/pair"
	"github.com/chaosforge/disease-qc-metric-diff/internal/rules"
)

// Options 是一次运行的输入。
type Options struct {
	// Inbox 是科室报送表的投递目录或单个文件（入站读，只读）。
	Inbox string
	// System 是系统侧系统数来源：文件路径，或 http(s) 接口地址。
	System string
	// Period 只跑某一期间（yyyy-mm）；空表示全部。
	Period string
	// Dept 只跑某一个科室；空表示全部。
	Dept string
	// CaliberPath 是口径字典路径。
	CaliberPath string
	// RuleTablePath 是阈值表路径。
	RuleTablePath string
	// HisToken 是 HIS 访问令牌（走接口时用；生产取环境变量）。
	HisToken string
}

// SourceInfo 记录本次读到了哪些来源文件。
type SourceInfo struct {
	Side  string `json:"side"`
	Form  string `json:"form"`
	File  string `json:"file"`
	Rows  int    `json:"rows"`
	Error int    `json:"row_errors"`
}

// RunInfo 记录本次运行的基本信息。
type RunInfo struct {
	Period         string `json:"period,omitempty"`
	Dept           string `json:"dept,omitempty"`
	CaliberFile    string `json:"caliber_file"`
	CaliberVersion string `json:"caliber_version"`
	IndicatorCount int    `json:"indicator_count"`
	RuleTableFile  string `json:"rule_table_file"`
	Threshold      string `json:"threshold"`
}

// Summary 是本轮结果的计数摘要。
type Summary struct {
	Samples      int `json:"samples"`
	Cells        int `json:"cells"`
	CellsOK      int `json:"cells_ok"`
	CellsRefused int `json:"cells_refused"`
	Entries      int `json:"entries"`
	Continuous   int `json:"continuous_deviation"`
	Single       int `json:"single_deviation"`
	Missing      int `json:"missing_report"`
	SourceMissed int `json:"source_missing"`
	RowErrors    int `json:"row_errors"`
	Files        int `json:"files"`
}

// Result 是一次运行的完整结果。
type Result struct {
	Run       RunInfo          `json:"run"`
	Summary   Summary          `json:"summary"`
	Sources   []SourceInfo     `json:"sources"`
	Entries   []model.Entry    `json:"entries"`
	Cells     []model.Cell     `json:"cells"`
	RowErrors []model.RowError `json:"row_errors"`
}

// Execute 跑一轮完整流程。
func Execute(opts Options) (*Result, error) {
	if opts.CaliberPath == "" {
		return nil, fmt.Errorf("缺少口径字典路径")
	}
	if opts.RuleTablePath == "" {
		return nil, fmt.Errorf("缺少阈值表路径")
	}
	dict, err := caliber.Load(opts.CaliberPath)
	if err != nil {
		return nil, err
	}
	table, err := rules.Load(opts.RuleTablePath)
	if err != nil {
		return nil, err
	}

	res := &Result{
		Run: RunInfo{
			Period:         opts.Period,
			Dept:           opts.Dept,
			CaliberFile:    opts.CaliberPath,
			CaliberVersion: dict.CurrentVersion(),
			IndicatorCount: dict.Meta.IndicatorCount,
			RuleTableFile:  opts.RuleTablePath,
			Threshold:      table.Defaults.Ratio.Describe(),
		},
		Entries:   []model.Entry{},
		Cells:     []model.Cell{},
		RowErrors: []model.RowError{},
		Sources:   []SourceInfo{},
	}

	// 报送侧：目录投递或单文件。坏行进报告，好行继续解析。
	var filings []model.FilingRow
	if opts.Inbox != "" {
		files, err := collectFiles(opts.Inbox)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			adapter, err := ingest.DetectFiling(f)
			if err != nil {
				res.RowErrors = append(res.RowErrors, model.RowError{
					Code: model.ErrUnsupportedForm, File: f, Row: 0, Message: err.Error(),
				})
				continue
			}
			rows, rowErrs, err := adapter.Read(f)
			if err != nil {
				res.RowErrors = append(res.RowErrors, model.RowError{
					Code: "file_read_failed", File: f, Row: 0, Message: err.Error(),
				})
				continue
			}
			res.RowErrors = append(res.RowErrors, rowErrs...)
			kept := filterFilings(rows, opts.Period, opts.Dept)
			filings = append(filings, kept...)
			res.Sources = append(res.Sources, SourceInfo{
				Side: "filing", Form: adapter.Name(), File: f, Rows: len(kept), Error: len(rowErrs),
			})
		}
	}

	// 系统侧：导出文件或 HIS 接口。系统侧读不到是上游故障，本轮不产出条目。
	var sysRows []model.SystemRow
	if opts.System != "" {
		rows, rowErrs, src, err := readSystem(opts)
		if err != nil {
			return nil, err
		}
		res.RowErrors = append(res.RowErrors, rowErrs...)
		sysRows = rows
		res.Sources = append(res.Sources, src)
	}

	res.Cells = pair.Judge(filings, sysRows, dict)
	res.Entries = rules.Evaluate(res.Cells, table, dict)
	res.Summary = summarize(res)
	res.Summary.Samples = len(filings) + len(sysRows)
	return res, nil
}

// readSystem 读取系统侧系统数：文件形态或 HIS 接口形态。
func readSystem(opts Options) ([]model.SystemRow, []model.RowError, SourceInfo, error) {
	src := SourceInfo{Side: "system"}
	if isURL(opts.System) {
		adapter := ingest.SystemHTTPAdapter{
			BaseURL: opts.System,
			Token:   opts.HisToken,
			Period:  opts.Period,
			Dept:    opts.Dept,
		}
		rows, rowErrs, err := adapter.Read(opts.System)
		if err != nil {
			return nil, nil, src, err
		}
		src.Form = adapter.Name()
		src.File = opts.System
		src.Rows = len(rows)
		src.Error = len(rowErrs)
		return filterSystems(rows, opts.Period, opts.Dept), rowErrs, src, nil
	}
	adapter := ingest.SystemFileAdapter{}
	rows, rowErrs, err := adapter.Read(opts.System)
	if err != nil {
		return nil, nil, src, err
	}
	src.Form = adapter.Name()
	src.File = opts.System
	src.Rows = len(rows)
	src.Error = len(rowErrs)
	return filterSystems(rows, opts.Period, opts.Dept), rowErrs, src, nil
}

// isURL 判断来源是否是接口地址。
func isURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// collectFiles 收集投递目录下的可读文件（递归）。单个文件时原样返回。
func collectFiles(inbox string) ([]string, error) {
	info, err := os.Stat(inbox)
	if err != nil {
		return nil, fmt.Errorf("读取投递目录 %s: %w", inbox, err)
	}
	if !info.IsDir() {
		return []string{inbox}, nil
	}
	var files []string
	err = filepath.Walk(inbox, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if fi.IsDir() {
			return nil
		}
		if strings.HasPrefix(filepath.Base(path), ".") {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("扫描投递目录 %s: %w", inbox, err)
	}
	sort.Strings(files)
	return files, nil
}

// filterFilings 按期间与科室过滤报送行。
func filterFilings(rows []model.FilingRow, period, dept string) []model.FilingRow {
	out := make([]model.FilingRow, 0, len(rows))
	for _, r := range rows {
		if period != "" && r.Period != period {
			continue
		}
		if dept != "" && r.DeptCode != dept {
			continue
		}
		out = append(out, r)
	}
	return out
}

// filterSystems 按期间与科室过滤系统行。
func filterSystems(rows []model.SystemRow, period, dept string) []model.SystemRow {
	out := make([]model.SystemRow, 0, len(rows))
	for _, r := range rows {
		if period != "" && r.Period != period {
			continue
		}
		if dept != "" && r.DeptCode != dept {
			continue
		}
		out = append(out, r)
	}
	return out
}

// summarize 统计本轮结果。
func summarize(res *Result) Summary {
	s := Summary{
		Cells:     len(res.Cells),
		Entries:   len(res.Entries),
		RowErrors: len(res.RowErrors),
		Files:     len(res.Sources),
	}
	for _, c := range res.Cells {
		if c.Verdict == model.VerdictOK {
			s.CellsOK++
		} else {
			s.CellsRefused++
		}
	}
	for _, e := range res.Entries {
		switch e.AnomalyKind {
		case model.AnomalyContinuousDeviation:
			s.Continuous++
		case model.AnomalySingleDeviation:
			s.Single++
		case model.AnomalyMissingReport:
			s.Missing++
		case model.AnomalySourceMissing:
			s.SourceMissed++
		}
	}
	return s
}
