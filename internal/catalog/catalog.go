// Package catalog 从口径字典派生指标目录、口径说明与脱敏样例语料，
// 保证字典里没有的指标进不了目录（对应参考实现从解析器目录生成函数表）。
package catalog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
)

// Entry 是指标目录的一条记录。
type Entry struct {
	Code               string `json:"code"`
	Name               string `json:"name"`
	CaliberVersion     string `json:"caliber_version"`
	SourceRef          string `json:"source_ref"`
	NumeratorFormula   string `json:"numerator_formula"`
	DenominatorFormula string `json:"denominator_formula"`
	GroupKey           string `json:"group_key"`
}

// Catalog 是指标目录。
type Catalog struct {
	Meta    caliber.Meta `json:"meta"`
	Entries []Entry      `json:"entries"`
}

// Build 从口径字典生成目录，条目数必须等于字典条目数。
func Build(d *caliber.Dictionary) Catalog {
	c := Catalog{Meta: d.Meta, Entries: []Entry{}}
	for _, ind := range d.Indicators {
		c.Entries = append(c.Entries, Entry{
			Code: ind.Code, Name: ind.Name, CaliberVersion: d.CurrentVersion(),
			SourceRef:        fmt.Sprintf("%s %s", ind.Source.DocNo, ind.Source.File),
			NumeratorFormula: ind.NumeratorScope, DenominatorFormula: ind.DenominatorScope,
			GroupKey: ind.Code,
		})
	}
	return c
}

// WriteJSON 把目录写到指定路径。
func WriteJSON(c Catalog, path string) error {
	if dir := filepath.Dir(path); dir != "" {
		_ = os.MkdirAll(dir, 0755)
	}
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0644)
}
