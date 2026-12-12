package caliber

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// excerptPath 是语料文字层底稿路径（相对本包）。
const excerptPath = "../../data/source/mrq_control_2021_extract.txt"

// normalizeCorpus 归一化语料底稿：去掉页码标记与全部空白，
// 让跨行 / 跨页的句子能连续比对。
func normalizeCorpus(s string) string {
	s = regexp.MustCompile(`<<<PAGE \d+>>>`).ReplaceAllString(s, "")
	s = strings.NewReplacer("[", "〔", "]", "〕", "【", "〔", "】", "〕").Replace(s)
	return regexp.MustCompile(`\s+`).ReplaceAllString(s, "")
}

// TestProvenance_EveryIndicatorTraceableToCorpus 是本项目的溯源门禁：
// 口径字典里每一条指标的定义、分子口径、分母口径、原文摘录，
// 都必须能在 domain/ 语料 PDF 的文字层底稿里逐句查到。
//
// 这条测试挡住的是「凭记忆写业务口径」——业务数字与规则必须来自官方原文。
func TestProvenance_EveryIndicatorTraceableToCorpus(t *testing.T) {
	raw, err := os.ReadFile(excerptPath)
	if err != nil {
		t.Fatalf("读取语料底稿失败: %v", err)
	}
	corpus := normalizeCorpus(string(raw))
	if corpus == "" {
		t.Fatal("语料底稿为空")
	}
	d := loadTestDict(t)
	for _, ind := range d.Indicators {
		checks := []struct {
			field string
			text  string
		}{
			{"source.excerpt", ind.Source.Excerpt},
			{"definition", ind.Definition},
			{"numerator_scope", ind.NumeratorScope},
		}
		for _, part := range strings.Split(ind.DenominatorScope, " / ") {
			checks = append(checks, struct {
				field string
				text  string
			}{"denominator_scope", part})
		}
		for _, c := range checks {
			if normalizeCorpus(c.text) == "" {
				t.Errorf("%s 的 %s 为空", ind.Code, c.field)
				continue
			}
			if !strings.Contains(corpus, normalizeCorpus(c.text)) {
				t.Errorf("%s 的 %s 在语料底稿里查不到: %q", ind.Code, c.field, c.text)
			}
		}
		if ind.Source.DocNo != "国卫办医函〔2021〕28号附件" {
			t.Errorf("%s 的文号 = %q", ind.Code, ind.Source.DocNo)
		}
		if !strings.HasSuffix(ind.Source.File, ".pdf") {
			t.Errorf("%s 的来源文件不是语料 PDF: %q", ind.Code, ind.Source.File)
		}
		if ind.Source.Page < 1 || ind.Source.Page > 11 {
			t.Errorf("%s 的页码 = %d，超出语料 PDF 页数", ind.Code, ind.Source.Page)
		}
	}
}

// TestProvenance_LegacyVersionCitedBySameDocument 校验 2011.1 沿用版本的依据
// 也来自同一份官方文件（2021 年版附件对病案首页四项指标的「说明」引述）。
func TestProvenance_LegacyVersionCitedBySameDocument(t *testing.T) {
	raw, err := os.ReadFile(excerptPath)
	if err != nil {
		t.Fatalf("读取语料底稿失败: %v", err)
	}
	corpus := normalizeCorpus(string(raw))
	for _, cite := range []string{"卫医政发〔2011〕84号", "国卫办医发〔2016〕24号"} {
		if !strings.Contains(corpus, normalizeCorpus(cite)) {
			t.Errorf("沿用版本依据 %q 在语料底稿里查不到", cite)
		}
	}
	d := loadTestDict(t)
	v, ok := d.LookupVersion("2011.1")
	if !ok {
		t.Fatal("字典里应登记 2011.1 沿用版本")
	}
	if len(v.AppliesTo) != 4 {
		t.Fatalf("2011.1 适用指标数 = %d，期望 4", len(v.AppliesTo))
	}
}
