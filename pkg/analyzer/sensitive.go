package analyzer

import (
	"strings"
)

func normalizeString(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, ".", " ")
	return s
}

func containsSensitiveKeyword(s string) (string, bool) {
	normalizedInput := normalizeString(s)
	
	for _, kw := range currentConfig.Sensitive.Keywords {
		normalizedKw := normalizeString(kw)
		
		if strings.Contains(normalizedInput, normalizedKw) {
			return kw, true
		}
		
		if strings.Contains(strings.ToLower(s), strings.ToLower(kw)) {
			return kw, true
		}
	}
	return "", false
}
