package caliber

import (
	"strings"
	"testing"
)

func dictForTest() *Dictionary {
	return &Dictionary{Indicators: []Indicator{
		{Code: "MER-TQ-03", NumeratorScope: "主要诊断填写正确病历数", DenominatorScope: "同期出院患者病历总数", Formula: "a/b*100%"},
		{Code: "MER-TQ-05", NumeratorScope: "主要手术填写正确病历数", DenominatorScope: "同期出院手术患者病历总数", Formula: "a/b*100%"},
	}}
}

func TestCaliber_BusinessLayer_RejectsWrongDenominator(t *testing.T) {
	d := dictForTest()
	d.Indicators[1].DenominatorScope = "同期出院患者病历总数"
	if err := ValidateBusiness(d); err == nil || !strings.Contains(err.Error(), "MER-TQ-05") {
		t.Fatalf("expected MER-TQ-05 business error, got %v", err)
	}
	d = dictForTest()
	d.Indicators[0].DenominatorScope = "同期出院手术患者病历总数"
	if err := ValidateBusiness(d); err == nil {
		t.Fatal("MER-TQ-04-style scope should be rejected")
	}
	if err := ValidateBusiness(dictForTest()); err != nil {
		t.Fatalf("valid dictionary rejected: %v", err)
	}
}

func TestCaliber_Gate_ReturnsExpectedCaliber(t *testing.T) {
	num, den, err := Gate("MER-TQ-05")
	if err != nil || num != "填写正确" || den != "同期出院手术患者病历总数" {
		t.Fatalf("gate result: %s %s %v", num, den, err)
	}
}
