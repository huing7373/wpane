package internal

import "unicode"

func ResolveTarget(target string) (string, error) {
	if isNumeric(target) {
		return target, nil
	}
	return FindLabel(target)
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
