package caliber

import (
	"path/filepath"
	"testing"
)

// dictPath 是口径字典路径（相对本包）。
const dictPath = "../../data/caliber_dictionary.yaml"

func loadTestDict(t *testing.T) *Dictionary {
	t.Helper()
	d, err := Load(dictPath)
	if err != nil {
		t.Fatalf("加载口径字典失败: %v", err)
	}
	return d
}

// TestDictionary_Has27Indicators 校验字典收录了官方 27 项指标。
func TestDictionary_Has27Indicators(t *testing.T) {
	d := loadTestDict(t)
	if len(d.Indicators) != 27 {
		t.Fatalf("指标数量 = %d，期望 27", len(d.Indicators))
	}
	if d.Meta.IndicatorCount != 27 {
		t.Fatalf("meta.indicator_count = %d，期望 27", d.Meta.IndicatorCount)
	}
	if d.Meta.DocNo != "国卫办医函〔2021〕28号附件" {
		t.Fatalf("文号 = %q，期望 国卫办医函〔2021〕28号附件", d.Meta.DocNo)
	}
}

// TestLookup 校验指标检索与未知指标。
func TestLookup(t *testing.T) {
	d := loadTestDict(t)
	ind, ok := d.Lookup("MER-TQ-05")
	if !ok {
		t.Fatal("MER-TQ-05 应在字典内")
	}
	if ind.DenominatorScope != "同期出院手术患者病历总数" {
		t.Fatalf("MER-TQ-05 分母口径 = %q，期望 同期出院手术患者病历总数", ind.DenominatorScope)
	}
	if _, ok := d.Lookup("MER-TQ-99"); ok {
		t.Fatal("MER-TQ-99 不应在字典内")
	}
}

// TestDeclaredScope 校验口径说明的解析：命中官方口径、命中他指标口径、命中不到。
func TestDeclaredScope(t *testing.T) {
	d := loadTestDict(t)
	scope, owner, ok := d.DeclaredScope("分母口径：同期出院手术患者病历总数")
	if !ok {
		t.Fatal("应能解析出分母口径")
	}
	if scope != "同期出院手术患者病历总数" {
		t.Fatalf("解析口径 = %q", scope)
	}
	if owner == nil || owner.Code != "MER-TQ-05" {
		t.Fatalf("口径归属指标 = %v，期望 MER-TQ-05", owner)
	}

	// 最长命中：含「同期出院手术患者病历总数」时不能被更短的「同期出院患者病历总数」抢走。
	scope, _, ok = d.DeclaredScope("分母：同期出院患者病历总数")
	if !ok || scope != "同期出院患者病历总数" {
		t.Fatalf("解析口径 = %q（命中 %v），期望 同期出院患者病历总数", scope, ok)
	}

	if _, _, ok := d.DeclaredScope("按本院惯例统计"); ok {
		t.Fatal("没有官方口径的说明不应被解析为命中")
	}
	if _, _, ok := d.DeclaredScope(""); ok {
		t.Fatal("空说明不应被解析为命中")
	}
}

// TestVersionApplies 校验口径版本的适用范围。
func TestVersionApplies(t *testing.T) {
	d := loadTestDict(t)
	if !d.VersionApplies("2021.1", "MER-TQ-04") {
		t.Fatal("2021.1 应适用于 MER-TQ-04")
	}
	if !d.VersionApplies("2011.1", "MER-TQ-04") {
		t.Fatal("2011.1 应适用于病案首页四项指标")
	}
	if d.VersionApplies("2011.1", "MER-TL-01") {
		t.Fatal("2011.1 不应适用于 MER-TL-01")
	}
	if d.VersionApplies("2010.1", "MER-TQ-04") {
		t.Fatal("未登记版本不应适用")
	}
}

// TestLoad_MissingFile 校验缺失字典时的报错。
func TestLoad_MissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatal("缺失字典应报错")
	}
}
