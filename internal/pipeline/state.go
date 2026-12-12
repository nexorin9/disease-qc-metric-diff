package pipeline

import "github.com/chaosforge/disease-qc-metric-diff/internal/model"

// PromoteAfterWriteback 只有出站写 2xx 成功才推进到 pending_review。
func PromoteAfterWriteback(id string, err error, promote func(string) error) error {
	if err != nil {
		return err // 保持 detected，记失败原因由调用方完成
	}
	return promote(id)
}

// ToDiscrepancy 把 CLI 产物条目转换为带四元实体键的业务条目。
func ToDiscrepancy(e model.Entry, runID string) model.Discrepancy {
	return model.Discrepancy{
		Key: model.EntityKey{DeptCode: e.DeptCode, IndicatorCode: e.IndicatorCode,
			Period: e.Period, CaliberVersion: e.CaliberVersion},
		FilingValue: e.FilingValue, SystemValue: e.SystemValue, Delta: e.Delta,
		CaliberVersion: e.CaliberVersion, AnomalyKind: e.AnomalyKind,
		Status: model.StatusDetected, RunID: runID, Reason: e.Reason,
	}
}
