package pair

// PairingDiagnostics 是每格的匹配诊断，供 run 摘要与界面使用。
type PairingDiagnostics struct {
	Key           string   `json:"key"`
	HitCount      int      `json:"hit_count"`
	CandidateKeys []string `json:"candidate_keys,omitempty"`
	RejectReason  string   `json:"reject_reason,omitempty"`
}

// Diagnose 构造一条诊断；正常配对时拒绝原因为空。
func Diagnose(key string, candidates []string, reason string) PairingDiagnostics {
	return PairingDiagnostics{Key: key, HitCount: len(candidates), CandidateKeys: candidates, RejectReason: reason}
}
