package service

import "strings"

func normalizeTechniqueItemTypes(itemTypes []string) []string {
	normalized := make([]string, 0, len(itemTypes))
	seen := make(map[string]struct{}, len(itemTypes))

	for _, itemType := range itemTypes {
		cleaned := strings.TrimSpace(itemType)
		key := strings.ToLower(cleaned)
		if key == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, cleaned)
	}

	return normalized
}
