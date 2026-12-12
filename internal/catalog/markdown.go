package catalog

import (
	"fmt"
	"regexp"
	"strings"
)

var headingRe = regexp.MustCompile("^## `([^`]+)` 口径\\s*$")

// Doc 是一条结构化口径说明。
type Doc struct {
	Code      string `json:"code"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	SourceRef string `json:"source_ref"`
}

// ParseDocs 正则解析「## `指标编号` 口径」段落；每段必须有出处，否则报错并指出段落位置。
func ParseDocs(markdown string) ([]Doc, error) {
	lines := strings.Split(markdown, "\n")
	docs := []Doc{}
	type section struct {
		code  string
		lines []string
		line  int
	}
	sections := []section{}
	for i, line := range lines {
		if m := headingRe.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil {
			sections = append(sections, section{code: m[1], line: i + 1})
			continue
		}
		if len(sections) > 0 {
			sections[len(sections)-1].lines = append(sections[len(sections)-1].lines, line)
		}
	}
	for _, s := range sections {
		source := ""
		body := []string{}
		for _, line := range s.lines {
			if strings.HasPrefix(strings.TrimSpace(line), "出处：") || strings.HasPrefix(strings.TrimSpace(line), "来源：") {
				source = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(line), "出处："), "来源："))
				continue
			}
			body = append(body, line)
		}
		if source == "" {
			return nil, fmt.Errorf("第 %d 行段落 %s 缺少出处（文号 + 文件名）", s.line, s.code)
		}
		docs = append(docs, Doc{Code: s.code, Title: s.code + " 口径", Body: strings.TrimSpace(strings.Join(body, "\n")), SourceRef: source})
	}
	return docs, nil
}
