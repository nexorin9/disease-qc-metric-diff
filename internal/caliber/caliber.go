// Package caliber 负责口径字典：加载、指标检索、口径版本登记，以及
// 「科室填报口径说明 → 官方分母口径」的解析与比对。
//
// 口径字典是本产品的权威资产，内容全部来自
// domain/corpus/records/mrq_control_2021_病案管理质量控制指标2021年版.pdf
// （国卫办医函〔2021〕28号附件），其 definition / numerator_scope /
// denominator_scope 必须能在 data/source/mrq_control_2021_extract.txt 里逐句查到，
// 由 provenance_test.go 自动核验。
package caliber

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// ValueKind 是官方公式的形态。
const (
	// ValueKindRatio 表示官方公式为「分子 ÷ 分母 × 100%」。
	ValueKindRatio = "ratio"
	// ValueKindWorkload 表示官方公式含两个以上因子（人均负担类）。
	ValueKindWorkload = "workload"
)

// SourceRef 指向官方原文的位置与摘录。
type SourceRef struct {
	File    string `yaml:"file" json:"file"`
	DocNo   string `yaml:"doc_no" json:"doc_no"`
	Page    int    `yaml:"page" json:"page"`
	Excerpt string `yaml:"excerpt" json:"excerpt"`
}

// Indicator 是字典中的一条指标口径。
type Indicator struct {
	Code             string    `yaml:"code" json:"code"`
	Ordinal          string    `yaml:"ordinal" json:"ordinal"`
	Name             string    `yaml:"name" json:"name"`
	Category         string    `yaml:"category" json:"category"`
	ValueKind        string    `yaml:"value_kind" json:"value_kind"`
	NumeratorScope   string    `yaml:"numerator_scope" json:"numerator_scope"`
	DenominatorScope string    `yaml:"denominator_scope" json:"denominator_scope"`
	Formula          string    `yaml:"formula" json:"formula"`
	Definition       string    `yaml:"definition" json:"definition"`
	Source           SourceRef `yaml:"source" json:"source"`
}

// Version 是一个已登记的指标口径版本。
type Version struct {
	Version   string   `yaml:"version" json:"version"`
	Status    string   `yaml:"status" json:"status"`
	DocNo     string   `yaml:"doc_no" json:"doc_no"`
	Source    string   `yaml:"source_file" json:"source_file"`
	AppliesTo []string `yaml:"applies_to" json:"applies_to"`
	Note      string   `yaml:"note" json:"note"`
}

// Meta 是字典级元信息。
type Meta struct {
	Title             string `yaml:"title" json:"title"`
	DocNo             string `yaml:"doc_no" json:"doc_no"`
	Issuer            string `yaml:"issuer" json:"issuer"`
	IssuedAt          string `yaml:"issued_at" json:"issued_at"`
	SourceFile        string `yaml:"source_file" json:"source_file"`
	SourceSha256_12   string `yaml:"source_sha256_12" json:"source_sha256_12"`
	SourceExcerptFile string `yaml:"source_excerpt_file" json:"source_excerpt_file"`
	CaliberVersion    string `yaml:"caliber_version" json:"caliber_version"`
	IndicatorCount    int    `yaml:"indicator_count" json:"indicator_count"`
}

// Dictionary 是加载后的口径字典。
type Dictionary struct {
	Meta       Meta        `yaml:"meta" json:"meta"`
	Versions   []Version   `yaml:"versions" json:"versions"`
	Indicators []Indicator `yaml:"indicators" json:"indicators"`

	byCode     map[string]*Indicator
	scopes     []string // 全部官方分母口径，按长度降序（最长优先匹配）
	scopeOwner map[string]*Indicator
}

// Load 从 YAML 路径加载口径字典。
func Load(path string) (*Dictionary, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取口径字典 %s: %w", path, err)
	}
	var d Dictionary
	if err := yaml.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("解析口径字典 %s: %w", path, err)
	}
	if len(d.Indicators) == 0 {
		return nil, fmt.Errorf("口径字典 %s 没有指标条目", path)
	}
	d.byCode = make(map[string]*Indicator, len(d.Indicators))
	d.scopeOwner = make(map[string]*Indicator)
	for i := range d.Indicators {
		ind := &d.Indicators[i]
		if ind.Code == "" {
			return nil, fmt.Errorf("口径字典 %s 存在没有编号的指标条目", path)
		}
		if _, dup := d.byCode[ind.Code]; dup {
			return nil, fmt.Errorf("口径字典 %s 中指标编号 %s 重复", path, ind.Code)
		}
		d.byCode[ind.Code] = ind
		if ind.DenominatorScope != "" && ind.ValueKind == ValueKindRatio {
			if _, dup := d.scopeOwner[ind.DenominatorScope]; !dup {
				d.scopeOwner[ind.DenominatorScope] = ind
				d.scopes = append(d.scopes, ind.DenominatorScope)
			}
		}
	}
	// 最长优先：避免「同期出院患者病历总数」被更长口径的子串误判。
	sort.Slice(d.scopes, func(i, j int) bool {
		if len(d.scopes[i]) != len(d.scopes[j]) {
			return len(d.scopes[i]) > len(d.scopes[j])
		}
		return d.scopes[i] < d.scopes[j]
	})
	return &d, nil
}

// Lookup 按指标编号取官方口径。
func (d *Dictionary) Lookup(code string) (*Indicator, bool) {
	ind, ok := d.byCode[code]
	return ind, ok
}

// Codes 返回全部指标编号（升序）。
func (d *Dictionary) Codes() []string {
	codes := make([]string, 0, len(d.Indicators))
	for _, ind := range d.Indicators {
		codes = append(codes, ind.Code)
	}
	sort.Strings(codes)
	return codes
}

// CurrentVersion 返回当前登记的口径版本号。
func (d *Dictionary) CurrentVersion() string { return d.Meta.CaliberVersion }

// LookupVersion 按版本号取版本登记条目。
func (d *Dictionary) LookupVersion(version string) (*Version, bool) {
	for i := range d.Versions {
		if d.Versions[i].Version == version {
			return &d.Versions[i], true
		}
	}
	return nil, false
}

// VersionApplies 判断某口径版本是否适用于某指标（AppliesTo 为 "*" 或空表示全部适用）。
func (d *Dictionary) VersionApplies(version, code string) bool {
	v, ok := d.LookupVersion(version)
	if !ok {
		return false
	}
	if len(v.AppliesTo) == 0 {
		return true
	}
	for _, c := range v.AppliesTo {
		if c == "*" || c == code {
			return true
		}
	}
	return false
}

// Normalize 把口径说明归一化：去掉空白与常见分隔符，只保留可比对的实义字符。
func Normalize(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case ' ', '\t', '\n', '\r', '　',
			':', '：', ',', '，', '、', '。', '.', ';', '；',
			'(', ')', '（', '）', '[', ']', '【', '】',
			'/', '\\', '÷', '×', 'x', '%', '=', '－', '-', '_', '#', '「', '」', '"', '\'':
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// DeclaredScope 从填报侧的口径说明中解析它声明的分母口径。
//
// 解析方式是把说明归一化后，在字典登记的官方分母口径里找最长命中；
// 返回命中的官方口径原文与该口径所属指标。命中不到时返回 ok=false，
// 调用方必须按「口径未声明」处理，不得默认按官方口径放行。
func (d *Dictionary) DeclaredScope(note string) (scope string, owner *Indicator, ok bool) {
	norm := Normalize(note)
	if norm == "" {
		return "", nil, false
	}
	for _, s := range d.scopes {
		if strings.Contains(norm, Normalize(s)) {
			return s, d.scopeOwner[s], true
		}
	}
	return "", nil, false
}

// ScopeOf 返回指标登记的官方分母口径。
func (d *Dictionary) ScopeOf(ind *Indicator) string {
	if ind == nil {
		return ""
	}
	return ind.DenominatorScope
}

// Basis 为指标条目生成一条依据（指向官方原文行）。
func Basis(ind *Indicator, field, excerpt string) model.Basis {
	if ind == nil {
		return model.Basis{Field: field, Excerpt: excerpt}
	}
	return model.Basis{
		IndicatorCode: ind.Code,
		Field:         field,
		DocNo:         ind.Source.DocNo,
		File:          ind.Source.File,
		Page:          ind.Source.Page,
		Excerpt:       excerpt,
	}
}

// MetaBasis 为字典级结论生成一条依据（例如「指标编号不在 27 项内」）。
func (d *Dictionary) MetaBasis(field, excerpt string) model.Basis {
	return model.Basis{
		Field:   field,
		DocNo:   d.Meta.DocNo,
		File:    d.Meta.SourceFile,
		Excerpt: excerpt,
	}
}
