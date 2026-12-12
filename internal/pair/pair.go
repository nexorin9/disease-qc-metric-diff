// Package pair 是逐格配对与口径闸门：把科室报送侧与系统侧的同一格配到一起，
// 先判口径能不能相减，再决定是否给差值。
//
// 判定顺序即业务顺序：
//
//	基数冲突 → 指标是否登记 → 口径版本（格式 / 登记 / 两侧一致）
//	→ 官方公式因子是否齐 → 填报侧声明的分母口径是否与官方一致
//	→ 分母非零、分子不超分母 → 才允许求差
//
// 任何一步不通过，都给出带官方依据的拒绝理由，绝不给出「看着合理的假差值」。
package pair

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/caliber"
	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// versionRe 是口径版本号的格式：年.序号（如 2021.1）。
var versionRe = regexp.MustCompile(`^\d{4}\.\d+$`)

// Judge 对两侧数据逐格配对并判定，返回每个配对键一条结论。
func Judge(filings []model.FilingRow, systems []model.SystemRow, dict *caliber.Dictionary) []model.Cell {
	fByKey := groupFilings(filings)
	sByKey := groupSystems(systems)

	keys := make([]model.Key, 0, len(fByKey)+len(sByKey))
	seen := map[model.Key]bool{}
	for k := range fByKey {
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	for k := range sByKey {
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })

	cells := make([]model.Cell, 0, len(keys))
	for _, k := range keys {
		cells = append(cells, judgeCell(k, fByKey[k], sByKey[k], dict))
	}
	return cells
}

// groupFilings 按配对键归集报送行。
func groupFilings(rows []model.FilingRow) map[model.Key][]model.FilingRow {
	out := map[model.Key][]model.FilingRow{}
	for _, r := range rows {
		out[r.Key] = append(out[r.Key], r)
	}
	return out
}

// groupSystems 按配对键归集系统行。
func groupSystems(rows []model.SystemRow) map[model.Key][]model.SystemRow {
	out := map[model.Key][]model.SystemRow{}
	for _, r := range rows {
		out[r.Key] = append(out[r.Key], r)
	}
	return out
}

// judgeCell 判定一个配对格子。
func judgeCell(key model.Key, fs []model.FilingRow, ss []model.SystemRow, dict *caliber.Dictionary) model.Cell {
	cell := model.Cell{Key: key, FilingRows: len(fs), SystemRows: len(ss)}

	switch {
	case len(fs) > 1 || len(ss) > 1:
		cell.Verdict = model.VerdictCardinalityConflict
		cell.Reason = fmt.Sprintf("同一配对键出现多行（报送 %d 行、系统 %d 行），无法一一配对", len(fs), len(ss))
		return cell
	case len(fs) == 0 && len(ss) == 0:
		return cell
	case len(fs) == 0:
		cell.Verdict = model.VerdictMissingReport
		cell.Reason = "系统侧有该格数据，科室本次未报送（缺报）"
		cell.SystemSource = ss[0].SourceFile
		return cell
	case len(ss) == 0:
		cell.Verdict = model.VerdictSourceMissing
		cell.Reason = "科室已报送，系统侧本次未取到该格数据；按未取到处理，不当作 0 参与差值"
		cell.FilingSource = fs[0].SourceFile
		if fs[0].Denominator > 0 {
			fv := ratio(fs[0].Numerator, fs[0].Denominator)
			cell.FilingValue = &fv
		}
		return cell
	}

	f, s := fs[0], ss[0]
	cell.FilingSource = f.SourceFile
	cell.SystemSource = s.SourceFile
	cell.CaliberVer = f.CaliberVersion

	ind, ok := dict.Lookup(f.IndicatorCode)
	if !ok {
		cell.Verdict = model.VerdictIndicatorUnknown
		cell.Reason = fmt.Sprintf("指标编号 %s 不在登记的 %d 项质控指标内", f.IndicatorCode, dict.Meta.IndicatorCount)
		cell.Basis = append(cell.Basis, dict.MetaBasis("indicator_registry",
			fmt.Sprintf("《%s》共 %d 项指标（%s）", dict.Meta.Title, dict.Meta.IndicatorCount, dict.Meta.DocNo)))
		return cell
	}

	// 口径版本：格式 → 登记 → 两侧一致。
	switch v, ok := checkVersion(dict, ind, f.CaliberVersion, s.CaliberVersion); {
	case !ok:
		cell.Verdict = v.Verdict
		cell.Reason = v.Reason
		cell.Basis = v.Basis
		return cell
	}

	// 官方公式因子齐不齐（人均负担类含第三个因子，两列报送表承载不了）。
	if ind.ValueKind == caliber.ValueKindWorkload {
		cell.Verdict = model.VerdictFormulaInputIncomplete
		cell.Reason = "官方计算公式含两个以上因子，报送表两列承载不了，按口径输入不完整拒绝出差值"
		cell.Basis = append(cell.Basis, caliber.Basis(ind, "formula", ind.Formula))
		return cell
	}

	// 填报侧声明的分母口径是否与官方一致。
	declared, owner, found := dict.DeclaredScope(f.CaliberNote)
	cell.DeclaredScp = declared
	cell.OfficialScp = ind.DenominatorScope
	if !found {
		cell.Verdict = model.VerdictCaliberScopeUndeclared
		cell.Reason = fmt.Sprintf("填报口径说明里没有可识别的分母口径，无法确认与官方口径一致，拒绝出差值（官方口径：%s）", ind.DenominatorScope)
		cell.Basis = append(cell.Basis, caliber.Basis(ind, "denominator_scope", ind.DenominatorScope))
		return cell
	}
	if declared != ind.DenominatorScope {
		cell.Verdict = model.VerdictCaliberScopeViolation
		cell.Reason = fmt.Sprintf("填报侧声明的分母口径「%s」与官方口径「%s」不一致，拒绝出差值", declared, ind.DenominatorScope)
		cell.Basis = append(cell.Basis, caliber.Basis(ind, "denominator_scope", ind.DenominatorScope))
		if owner != nil {
			cell.Basis = append(cell.Basis, caliber.Basis(owner, "denominator_scope",
				fmt.Sprintf("%s（%s）官方分母口径：%s", owner.Name, owner.Code, owner.DenominatorScope)))
		}
		return cell
	}

	// 数值闸门：分母非零、分子不超分母（官方公式的分子是分母的子集）。
	if f.Denominator == 0 || s.Denominator == 0 {
		cell.Verdict = model.VerdictDenominatorZero
		cell.Reason = "分母为 0，官方公式不可计算，拒绝出差值"
		cell.Basis = append(cell.Basis, caliber.Basis(ind, "formula", ind.Formula))
		return cell
	}
	if f.Numerator > f.Denominator || s.Numerator > s.Denominator {
		side := "报送侧"
		if s.Numerator > s.Denominator {
			side = "系统侧"
		}
		cell.Verdict = model.VerdictNumeratorExceedsDenominator
		cell.Reason = fmt.Sprintf("%s分子大于分母，与官方公式（分子是分母的子集）矛盾，报错不参与差值", side)
		cell.Basis = append(cell.Basis, caliber.Basis(ind, "definition", ind.Definition))
		return cell
	}

	fv := ratio(f.Numerator, f.Denominator)
	sv := ratio(s.Numerator, s.Denominator)
	delta := round(fv-sv, 6)
	cell.Verdict = model.VerdictOK
	cell.Reason = "两侧口径版本与分母口径一致，数值合法，允许求差"
	cell.FilingValue = &fv
	cell.SystemValue = &sv
	cell.Delta = &delta
	cell.Basis = append(cell.Basis, caliber.Basis(ind, "formula", ind.Formula))
	return cell
}

// versionProblem 是口径版本检查的问题。
type versionProblem struct {
	Verdict model.Verdict
	Reason  string
	Basis   []model.Basis
}

// checkVersion 校验两侧口径版本：格式合法、已登记、且彼此一致。
func checkVersion(dict *caliber.Dictionary, ind *caliber.Indicator, fv, sv string) (versionProblem, bool) {
	if !versionRe.MatchString(fv) {
		return versionProblem{
			Verdict: model.VerdictCaliberVersionMalformed,
			Reason:  fmt.Sprintf("报送侧口径版本号 %q 格式非法（应为 年.序号，如 2021.1），拒绝出差值", fv),
			Basis:   []model.Basis{dict.MetaBasis("caliber_version", "已登记口径版本："+versionList(dict))},
		}, false
	}
	if !versionRe.MatchString(sv) {
		return versionProblem{
			Verdict: model.VerdictCaliberVersionMalformed,
			Reason:  fmt.Sprintf("系统侧口径版本号 %q 格式非法（应为 年.序号，如 2021.1），拒绝出差值", sv),
			Basis:   []model.Basis{dict.MetaBasis("caliber_version", "已登记口径版本："+versionList(dict))},
		}, false
	}
	if !dict.VersionApplies(fv, ind.Code) {
		return versionProblem{
			Verdict: model.VerdictCaliberVersionUnregistered,
			Reason:  fmt.Sprintf("报送侧口径版本 %s 未在版本登记表中登记（或不适用于 %s），拒绝出差值", fv, ind.Code),
			Basis:   []model.Basis{dict.MetaBasis("caliber_version", "已登记口径版本："+versionList(dict))},
		}, false
	}
	if !dict.VersionApplies(sv, ind.Code) {
		return versionProblem{
			Verdict: model.VerdictCaliberVersionUnregistered,
			Reason:  fmt.Sprintf("系统侧口径版本 %s 未在版本登记表中登记（或不适用于 %s），拒绝出差值", sv, ind.Code),
			Basis:   []model.Basis{dict.MetaBasis("caliber_version", "已登记口径版本："+versionList(dict))},
		}, false
	}
	if fv != sv {
		return versionProblem{
			Verdict: model.VerdictCaliberVersionMismatch,
			Reason:  fmt.Sprintf("两侧口径版本不一致（报送 %s / 系统 %s），拒绝出差值", fv, sv),
			Basis:   []model.Basis{dict.MetaBasis("caliber_version", "已登记口径版本："+versionList(dict))},
		}, false
	}
	return versionProblem{}, true
}

// versionList 列出已登记的口径版本。
func versionList(dict *caliber.Dictionary) string {
	parts := make([]string, 0, len(dict.Versions))
	for _, v := range dict.Versions {
		parts = append(parts, fmt.Sprintf("%s（%s，%s）", v.Version, v.Status, v.DocNo))
	}
	return strings.Join(parts, "；")
}

// ratio 计算率（百分数）。
func ratio(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return round(float64(n)/float64(d)*100, 6)
}

// round 四舍五入到指定小数位，避免浮点尾差进台账。
func round(v float64, digits int) float64 {
	p := math.Pow(10, float64(digits))
	return math.Round(v*p) / p
}
