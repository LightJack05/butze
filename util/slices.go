package util

import "slices"

// UniqStringSlice sorts slice and reduces it so every value only appears once. The slice is copied and slice not modified.
func UniqStringSlice(slice []string) (ret []string) {
	ret = slices.Clone(slice)
	slices.Sort(ret)
	ret = slices.Compact(ret)
	return
}
