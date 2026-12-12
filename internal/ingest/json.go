package ingest

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// JSONAdapter 读取接口导出件（.json），顶层为对象数组。
type JSONAdapter struct{}

// Name 返回形态名。
func (JSONAdapter) Name() string { return "json" }

// Extensions 返回支持的扩展名。
func (JSONAdapter) Extensions() []string { return []string{".json"} }

// Read 读取一个 json 文件（科室报送表形态）。
func (JSONAdapter) Read(path string) ([]model.FilingRow, []model.RowError, error) {
	objs, err := readJSONObjects(path)
	if err != nil {
		return nil, nil, err
	}
	var rows []model.FilingRow
	var rowErrs []model.RowError
	for i, o := range objs {
		rowNum := i + 1
		raw := jsonToRaw(o)
		row, rowErr := buildFiling(raw, path, rowNum)
		if rowErr != nil {
			rowErrs = append(rowErrs, *rowErr)
			continue
		}
		rows = append(rows, row)
	}
	return rows, rowErrs, nil
}

// readJSONObjects 读取 json 文件，接受三种顶层形态：
// 对象数组、{"items":[...]}、{"rows":[...]}。
func readJSONObjects(path string) ([]map[string]any, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 %s: %w", path, err)
	}
	return readJSONObjectsFromBytes(raw, path)
}

// readJSONObjectsFromBytes 解析 JSON 字节流，顶层形态同上。
func readJSONObjectsFromBytes(raw []byte, name string) ([]map[string]any, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, fmt.Errorf("%s 是空文件", name)
	}
	var anyTop any
	if err := json.Unmarshal(raw, &anyTop); err != nil {
		return nil, fmt.Errorf("解析 %s: %w", name, err)
	}
	switch v := anyTop.(type) {
	case []any:
		return toObjects(v, name)
	case map[string]any:
		for _, key := range []string{"items", "rows", "data"} {
			if arr, ok := v[key].([]any); ok {
				return toObjects(arr, name)
			}
		}
		return []map[string]any{v}, nil
	default:
		return nil, fmt.Errorf("%s 的顶层 JSON 不是对象数组", name)
	}
}

// toObjects 把任意数组转成对象数组，非对象元素报文件级错误。
func toObjects(arr []any, path string) ([]map[string]any, error) {
	out := make([]map[string]any, 0, len(arr))
	for i, item := range arr {
		obj, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s 第 %d 条记录不是对象", path, i+1)
		}
		out = append(out, obj)
	}
	return out, nil
}

// jsonToRaw 把 JSON 对象转成原始行（数值统一转成字符串）。
func jsonToRaw(obj map[string]any) rawRow {
	raw := rawRow{}
	for k, v := range obj {
		raw[k] = valueToString(v)
	}
	return raw
}

// valueToString 把 JSON 值转成字符串。
func valueToString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case json.Number:
		return t.String()
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

// jsonSystemRows 供系统侧文件 / HTTP 适配器使用。
func jsonSystemRows(path string, objs []map[string]any) ([]model.SystemRow, []model.RowError, error) {
	var rows []model.SystemRow
	var rowErrs []model.RowError
	for i, o := range objs {
		rowNum := i + 1
		row, rowErr := buildSystem(jsonToRaw(o), path, rowNum)
		if rowErr != nil {
			rowErrs = append(rowErrs, *rowErr)
			continue
		}
		if cc, ok := o["case_codes"].(map[string]any); ok {
			row.CaseCodes = map[string]int{}
			for k, v := range cc {
				if n, err := strconv.Atoi(valueToString(v)); err == nil {
					row.CaseCodes[k] = n
				}
			}
		}
		if sw, ok := o["stats_window"].(map[string]any); ok {
			row.StatsWindow = model.StatsWindow{
				From: valueToString(sw["from"]),
				To:   valueToString(sw["to"]),
			}
		}
		rows = append(rows, row)
	}
	return rows, rowErrs, nil
}
