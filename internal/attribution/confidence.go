package attribution

import "strings"

// ConfidenceTier 把模型给出的 confidence 归一到 high / medium / low 三档。
func ConfidenceTier(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "high", "0.8", "0.9", "1", "1.0":
		return "high"
	case "medium", "mid", "0.5", "0.6", "0.7":
		return "medium"
	default:
		return "low"
	}
}
