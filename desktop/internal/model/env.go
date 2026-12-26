package model

import (
	"slices"
	"strings"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

func NormalizeEnvKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func EnvKeyExists(key string, existing []api.EnvConfig) bool {
	if key == "" {
		return false
	}
	return slices.ContainsFunc(existing, func(e api.EnvConfig) bool { return e.Key == key })
}

func HasEdgeSpace(v string) bool {
	return v != strings.TrimSpace(v)
}
