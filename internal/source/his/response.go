package his

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/chaosforge/disease-qc-metric-diff/internal/model"
)

// response 是 HIS 响应的最小字段集。
type response struct {
	Items []struct {
		IndicatorCode  string         `json:"indicator_code"`
		Numerator      interface{}    `json:"numerator"`
		Denominator    interface{}    `json:"denominator"`
		CaliberVersion string         `json:"caliber_version"`
		CaliberNote    string         `json:"caliber_note"`
		CaseCodes      map[string]int `json:"case_codes"`
		StatsWindow    struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"stats_window"`
	} `json:"items"`
}

// ParseResponse 映射响应字段；缺字段 / 类型不符给字段级错误码。
func ParseResponse(body []byte, period, dept string) ([]model.SystemRow, error) {
	var resp response
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.UseNumber()
	if err := dec.Decode(&resp); err != nil {
		return nil, &Error{Code: "unparseable", Err: fmt.Errorf("HIS 响应不是 JSON: %w", err)}
	}
	rows := make([]model.SystemRow, 0, len(resp.Items))
	for i, item := range resp.Items {
		if item.IndicatorCode == "" || item.CaliberVersion == "" {
			return nil, &Error{Code: "field_missing", Err: fmt.Errorf("items[%d] 缺 indicator_code 或 caliber_version", i)}
		}
		num, err := parseIntPath(item.Numerator)
		if err != nil {
			return nil, &Error{Code: "field_type_invalid", Err: fmt.Errorf("items[%d].numerator: %w", i, err)}
		}
		den, err := parseIntPath(item.Denominator)
		if err != nil {
			return nil, &Error{Code: "field_type_invalid", Err: fmt.Errorf("items[%d].denominator: %w", i, err)}
		}
		rows = append(rows, model.SystemRow{
			Key:            model.Key{DeptCode: dept, IndicatorCode: item.IndicatorCode, Period: period},
			CaliberVersion: item.CaliberVersion,
			Numerator:      num,
			Denominator:    den,
			CaliberNote:    item.CaliberNote,
			CaseCodes:      item.CaseCodes,
			StatsWindow:    model.StatsWindow{From: item.StatsWindow.From, To: item.StatsWindow.To},
			SourceFile:     "his:http",
		})
	}
	return rows, nil
}
