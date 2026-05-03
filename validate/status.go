package validate

import (
	"fmt"
	"slices"
	"strings"
)

var validStatuses = []string{"todo", "in-progress", "done"}

func ParseStatus(s string) (string, error) {
	normalized := strings.TrimSpace(strings.ToLower(s))
	if slices.Contains(validStatuses, normalized) {
		return normalized, nil
	}
	return "", fmt.Errorf("invalid status %q, must be one of: %s", s, strings.Join(validStatuses, ", "))
}
