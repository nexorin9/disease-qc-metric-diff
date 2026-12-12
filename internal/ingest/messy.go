package ingest

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
	"io"
)

// DecodeCell 按 UTF-8 优先、GBK 降级解码单元格；第二个返回值标记是否发生降级。
func DecodeCell(raw []byte) (string, bool) {
	if utf8.Valid(raw) {
		return string(raw), false
	}
	decoded, _, err := transform.Bytes(simplifiedchinese.GBK.NewDecoder(), raw)
	if err != nil {
		return string(raw), true
	}
	return string(decoded), true
}

// ReadText 从流解码文本，返回文本与是否按 GBK 降级。
func ReadText(r io.Reader) (string, bool, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", false, err
	}
	text, gbk := DecodeCell(raw)
	return text, gbk, nil
}

// NormalizeMessy 归一空白、千分位与全角数字，并记录超长截断。
func NormalizeMessy(v string, maxLen int) (string, bool) {
	s := strings.TrimSpace(v)
	s = strings.ReplaceAll(s, ",", "")
	s = strings.NewReplacer("０", "0", "１", "1", "２", "2", "３", "3", "４", "4",
		"５", "5", "６", "6", "７", "7", "８", "8", "９", "9").Replace(s)
	truncated := maxLen > 0 && len([]rune(s)) > maxLen
	if truncated {
		s = string([]rune(s)[:maxLen])
	}
	return s, truncated
}
