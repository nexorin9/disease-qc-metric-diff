// Package ingest 是取数适配层：把不同形态的「科室报送表」与「系统侧系统数」
// 读成统一内部结构，并对每种形态各自负责失败路径与行级错误报告。
//
// 形态与适配器一一对应：
//
//	科室报送表（入站读，目录投递、只读）
//	  - csv   表格导出件（UTF-8 / GBK 自动判别）
//	  - xlsx  Excel 报送表（工作表「指标填报」优先）
//	  - json  接口导出件
//
//	系统侧系统数（出站读）
//	  - file  院内系统导出的统计文件（JSON）
//	  - http  HIS 病案统计接口（GET + Bearer，5xx 退避重试）
//
// 纪律：坏行进错误报告、好行继续解析，不整表丢弃；适配器不静默吞错。
package ingest

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// 规范化列名。两种形态共用同一套内部字段，列名映射由 Alias 完成。
const (
	ColIndicatorCode = "indicator_code"
	ColDeptCode      = "dept_code"
	ColPeriod        = "period"
	ColCaliberVer    = "caliber_version"
	ColNumerator     = "numerator"
	ColDenominator   = "denominator"
	ColCaliberNote   = "caliber_note"
)

// aliases 是列名别名表：院内报送表常用中文列头，接口导出用英文列名。
var aliases = map[string]string{
	"indicator_code": ColIndicatorCode, "指标编号": ColIndicatorCode, "指标代码": ColIndicatorCode, "质控指标编号": ColIndicatorCode,
	"dept_code": ColDeptCode, "科室代码": ColDeptCode, "科室编码": ColDeptCode, "报送科室": ColDeptCode,
	"period": ColPeriod, "期间": ColPeriod, "统计期间": ColPeriod, "上报月份": ColPeriod,
	"caliber_version": ColCaliberVer, "口径版本": ColCaliberVer, "指标口径版本": ColCaliberVer,
	"numerator": ColNumerator, "分子": ColNumerator, "分子数": ColNumerator,
	"denominator": ColDenominator, "分母": ColDenominator, "分母数": ColDenominator,
	"caliber_note": ColCaliberNote, "口径说明": ColCaliberNote, "分母口径": ColCaliberNote, "口径备注": ColCaliberNote,
}

// required 列出必填列。缺任一列值 → 该行报错，不进解析结果。
var required = []string{ColIndicatorCode, ColDeptCode, ColPeriod, ColCaliberVer, ColNumerator, ColDenominator}

var periodRe = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

// CanonicalColumn 把原始列名映射到规范化列名；未知列返回空串。
func CanonicalColumn(name string) string {
	key := strings.TrimSpace(strings.TrimPrefix(name, "\ufeff"))
	key = strings.TrimSuffix(key, "\ufeff")
	if c, ok := aliases[strings.ToLower(key)]; ok {
		return c
	}
	if c, ok := aliases[key]; ok {
		return c
	}
	return ""
}

// rawRow 是一行原始字段（原始列名 → 原始字符串）。
type rawRow map[string]string

// buildFiling 把一行原始字段装配成 FilingRow，并逐项校验。
// 校验失败返回行级错误，调用方记录后继续处理下一行。
func buildFiling(r rawRow, file string, rowNum int) (model.FilingRow, *model.RowError) {
	get := func(col string) string {
		for k, v := range r {
			if CanonicalColumn(k) == col {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	for _, col := range required {
		if get(col) == "" {
			err := model.RowError{
				Code:    model.ErrRequiredFieldMissing,
				File:    file,
				Row:     rowNum,
				Column:  col,
				Message: fmt.Sprintf("必填列 %s 为空", col),
			}
			return model.FilingRow{}, &err
		}
	}
	num, err := strconv.Atoi(get(ColNumerator))
	if err != nil {
		e := model.RowError{Code: model.ErrNotANumber, File: file, Row: rowNum, Column: ColNumerator, Message: fmt.Sprintf("分子不是整数: %q", get(ColNumerator))}
		return model.FilingRow{}, &e
	}
	den, err := strconv.Atoi(get(ColDenominator))
	if err != nil {
		e := model.RowError{Code: model.ErrNotANumber, File: file, Row: rowNum, Column: ColDenominator, Message: fmt.Sprintf("分母不是整数: %q", get(ColDenominator))}
		return model.FilingRow{}, &e
	}
	if num < 0 || den < 0 {
		e := model.RowError{Code: model.ErrNegativeNumber, File: file, Row: rowNum, Column: ColNumerator, Message: fmt.Sprintf("分子分母不得为负: 分子=%d 分母=%d", num, den)}
		return model.FilingRow{}, &e
	}
	if !periodRe.MatchString(get(ColPeriod)) {
		e := model.RowError{Code: model.ErrMalformedPeriod, File: file, Row: rowNum, Column: ColPeriod, Message: fmt.Sprintf("期间格式应为 yyyy-mm: %q", get(ColPeriod))}
		return model.FilingRow{}, &e
	}
	return model.FilingRow{
		Key: model.Key{
			DeptCode:      get(ColDeptCode),
			IndicatorCode: get(ColIndicatorCode),
			Period:        get(ColPeriod),
		},
		CaliberVersion: get(ColCaliberVer),
		Numerator:      num,
		Denominator:    den,
		CaliberNote:    get(ColCaliberNote),
		SourceFile:     file,
		SourceRow:      rowNum,
	}, nil
}

// buildSystem 把一行原始字段装配成 SystemRow，校验规则与报送表一致。
func buildSystem(r rawRow, file string, rowNum int) (model.SystemRow, *model.RowError) {
	get := func(col string) string {
		for k, v := range r {
			if CanonicalColumn(k) == col {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	for _, col := range required {
		if get(col) == "" {
			err := model.RowError{
				Code:    model.ErrRequiredFieldMissing,
				File:    file,
				Row:     rowNum,
				Column:  col,
				Message: fmt.Sprintf("必填列 %s 为空", col),
			}
			return model.SystemRow{}, &err
		}
	}
	num, err := strconv.Atoi(get(ColNumerator))
	if err != nil {
		e := model.RowError{Code: model.ErrNotANumber, File: file, Row: rowNum, Column: ColNumerator, Message: fmt.Sprintf("分子不是整数: %q", get(ColNumerator))}
		return model.SystemRow{}, &e
	}
	den, err := strconv.Atoi(get(ColDenominator))
	if err != nil {
		e := model.RowError{Code: model.ErrNotANumber, File: file, Row: rowNum, Column: ColDenominator, Message: fmt.Sprintf("分母不是整数: %q", get(ColDenominator))}
		return model.SystemRow{}, &e
	}
	if num < 0 || den < 0 {
		e := model.RowError{Code: model.ErrNegativeNumber, File: file, Row: rowNum, Column: ColNumerator, Message: fmt.Sprintf("分子分母不得为负: 分子=%d 分母=%d", num, den)}
		return model.SystemRow{}, &e
	}
	if !periodRe.MatchString(get(ColPeriod)) {
		e := model.RowError{Code: model.ErrMalformedPeriod, File: file, Row: rowNum, Column: ColPeriod, Message: fmt.Sprintf("期间格式应为 yyyy-mm: %q", get(ColPeriod))}
		return model.SystemRow{}, &e
	}
	return model.SystemRow{
		Key: model.Key{
			DeptCode:      get(ColDeptCode),
			IndicatorCode: get(ColIndicatorCode),
			Period:        get(ColPeriod),
		},
		CaliberVersion: get(ColCaliberVer),
		Numerator:      num,
		Denominator:    den,
		CaliberNote:    get(ColCaliberNote),
		SourceFile:     file,
		SourceRow:      rowNum,
	}, nil
}

// FilingAdapter 是一种「科室报送表」形态的读取器。
type FilingAdapter interface {
	// Name 返回形态名（出现在运行摘要与错误报告里）。
	Name() string
	// Extensions 返回该形态支持的扩展名（小写，含点）。
	Extensions() []string
	// Read 读取一个文件，返回装配好的行与行级错误。
	// 文件级错误（打不开、表结构不对）返回 error；行级问题返回 RowError。
	Read(path string) ([]model.FilingRow, []model.RowError, error)
}

// SystemAdapter 是一种「系统侧系统数」形态的读取器。
type SystemAdapter interface {
	// Name 返回形态名。
	Name() string
	// Read 读取系统侧数据，返回装配好的行与行级错误。
	Read(path string) ([]model.SystemRow, []model.RowError, error)
}

// FilingAdapters 返回全部可用的报送表适配器。
func FilingAdapters() []FilingAdapter {
	return []FilingAdapter{CSVAdapter{}, XLSXAdapter{}, JSONAdapter{}}
}

// DetectFiling 按扩展名选择报送表适配器；没有可用适配器时返回错误。
func DetectFiling(path string) (FilingAdapter, error) {
	ext := strings.ToLower(filepath.Ext(path))
	for _, a := range FilingAdapters() {
		for _, e := range a.Extensions() {
			if e == ext {
				return a, nil
			}
		}
	}
	return nil, fmt.Errorf("%w: %s（支持 %s）", errUnsupported(path), path, strings.Join(supportedExts(), "、"))
}

// supportedExts 汇总所有报送表形态的扩展名，用于错误提示。
func supportedExts() []string {
	var out []string
	for _, a := range FilingAdapters() {
		out = append(out, a.Extensions()...)
	}
	return out
}

// unsupportedErr 包装形态不支持的错误，附带 model 错误码。
type unsupportedErr struct {
	path string
}

func (e unsupportedErr) Error() string {
	return fmt.Sprintf("不支持的文件形态: %s", e.path)
}

func errUnsupported(path string) error { return unsupportedErr{path: path} }
