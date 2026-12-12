package rules

// priority 是异常分类优先级：主因决定呈现与交办口径。
var priority = []string{
	"caliber_mismatch", "ambiguous", "source_unavailable",
	"missing_report", "continuous_deviation", "same_value_diff_source",
}

// ClassifyKinds 从同格命中的异常集合中取主因，其余进 secondary_kinds。
func ClassifyKinds(kinds []string) (string, []string) {
	seen := map[string]bool{}
	for _, k := range kinds {
		seen[k] = true
	}
	primary := ""
	secondary := []string{}
	for _, k := range priority {
		if !seen[k] {
			continue
		}
		if primary == "" {
			primary = k
		} else {
			secondary = append(secondary, k)
		}
	}
	for k := range seen {
		known := false
		for _, p := range priority {
			if p == k {
				known = true
			}
		}
		if !known {
			secondary = append(secondary, k)
		}
	}
	if primary == "" && len(kinds) > 0 {
		primary = kinds[0]
	}
	return primary, secondary
}
