package pair

// ExtraLabel 是差值条目可携带的额外标签（出处、分子分母、统计窗口）。
type ExtraLabel struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Include 按规格挑选要随条目携带的额外标签。
func Include(spec PairingSpec, available []ExtraLabel) []ExtraLabel {
	if len(spec.Include) == 0 {
		return nil
	}
	want := map[string]bool{}
	for _, name := range spec.Include {
		want[name] = true
	}
	out := []ExtraLabel{}
	for _, l := range available {
		if want[l.Name] {
			out = append(out, l)
		}
	}
	return out
}
