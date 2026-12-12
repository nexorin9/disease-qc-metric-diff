package catalog

import (
	"fmt"
	"math/rand"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
)

// CorpusRow 是一行脱敏样例：报送侧 + 系统侧 + 注入的回归标记。
type CorpusRow struct {
	DeptCode          string `json:"dept_code"`
	IndicatorCode     string `json:"indicator_code"`
	Period            string `json:"period"`
	CaliberVersion    string `json:"caliber_version"`
	Numerator         int    `json:"numerator"`
	Denominator       int    `json:"denominator"`
	CaliberNote       string `json:"caliber_note"`
	SystemNumerator   int    `json:"system_numerator"`
	SystemDenominator int    `json:"system_denominator"`
	SystemVersion     string `json:"system_version"`
	Dirty             bool   `json:"dirty,omitempty"`
	Conflict          bool   `json:"conflict,omitempty"`
	ValueKind         string `json:"value_kind,omitempty"`
}

// CorpusOptions 控制生成规模。
type CorpusOptions struct {
	Depts      int
	Indicators int
	Periods    int
	Seed       int64
}

// periodAt 从 2023-01 起算第 i 期。
func periodAt(i int) string {
	year := 2023 + i/12
	month := i%12 + 1
	return fmt.Sprintf("%d-%02d", year, month)
}

// GenerateCorpus 从口径字典生成脱敏样例；固定种子保证两次结果一致。
func GenerateCorpus(d *caliber.Dictionary, opts CorpusOptions) ([]CorpusRow, error) {
	if opts.Depts <= 0 || opts.Indicators <= 0 || opts.Periods <= 0 {
		return nil, fmt.Errorf("生成规模须为正数")
	}
	if opts.Indicators > len(d.Indicators) {
		return nil, fmt.Errorf("指标数 %d 超过字典条目数 %d", opts.Indicators, len(d.Indicators))
	}
	rng := rand.New(rand.NewSource(opts.Seed))
	version := d.CurrentVersion()
	rows := make([]CorpusRow, 0, opts.Depts*opts.Indicators*opts.Periods)
	for dept := 1; dept <= opts.Depts; dept++ {
		for ind := 0; ind < opts.Indicators; ind++ {
			item := d.Indicators[ind]
			for p := 0; p < opts.Periods; p++ {
				den := rng.Intn(80) + 20
				num := rng.Intn(den + 1)
				sysNum := rng.Intn(den + 1)
				row := CorpusRow{
					DeptCode: fmt.Sprintf("%04d", dept), IndicatorCode: item.Code, Period: periodAt(p),
					CaliberVersion: version, Numerator: num, Denominator: den,
					CaliberNote: item.DenominatorScope, SystemNumerator: sysNum, SystemDenominator: den,
					SystemVersion: version, ValueKind: item.ValueKind,
				}
				idx := len(rows)
				if idx%20 == 3 {
					row.Dirty = true
					row.Numerator = den + idx%3 + 1 // 分子大于分母
				}
				if idx%33 == 5 {
					row.Conflict = true
					row.SystemVersion = "2011.1"
				}
				rows = append(rows, row)
			}
		}
	}
	return rows, nil
}
