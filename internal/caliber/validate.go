package caliber

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	officialCodeRe = regexp.MustCompile(`^[A-Z][A-Z0-9&.-]*$`)
	localCodeRe    = regexp.MustCompile(`^SD-[A-Z0-9]+@[A-Za-z0-9._-]+$`)
)

// OfficialCodes 返回 embedded 清单中的官方指标编号（忽略 # 注释行）。
func OfficialCodes(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "|")
		code := strings.TrimSpace(parts[0])
		tag := ""
		if len(parts) > 1 {
			tag = strings.TrimSpace(parts[1])
		}
		out[code] = tag
	}
	return out, nil
}

// ValidateDictionary 执行字典层校验：编号必须在官方 27 项或院内扩展清单内；
// 院内扩展必须显式标注经验推断。
func ValidateDictionary(d *Dictionary, officialPath string) error {
	codes, err := OfficialCodes(officialPath)
	if err != nil {
		return fmt.Errorf("读取官方指标清单: %w", err)
	}
	for _, ind := range d.Indicators {
		code := strings.TrimSpace(ind.Code)
		if _, ok := codes[code]; ok {
			if !officialCodeRe.MatchString(code) {
				return fmt.Errorf("指标 %s 编号格式非法", code)
			}
			continue
		}
		if localCodeRe.MatchString(code) {
			if !strings.Contains(ind.Definition+ind.Source.DocNo, "经验推断") {
				return fmt.Errorf("院内扩展指标 %s 未标注（经验推断）", code)
			}
			continue
		}
		return fmt.Errorf("指标 %s 不在官方 %d 项清单内，也不是合法的院内扩展编号", code, len(codes))
	}
	return nil
}
