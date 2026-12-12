package attribution

import (
	"fmt"
	"strings"
)

var clinicalAdvice = []string{"建议服用", "诊断为", "停药", "加量", "处方", "治疗方案", "手术建议"}

// CheckBoundary 安全边界：归因文本不得出现诊疗建议形态措辞。
func CheckBoundary(r Result) error {
	text := r.Summary + " " + r.LikelyCaliberReason + " " + r.SuggestedCheck
	for _, phrase := range clinicalAdvice {
		if strings.Contains(text, phrase) {
			return &Error{Code: ErrBoundary, Err: fmt.Errorf("归因文本含诊疗建议措辞 %q，拒绝该归因", phrase)}
		}
	}
	return nil
}
