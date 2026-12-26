package model

import (
	"testing"

	"github.com/theopenbee/openbee/desktop/internal/api"
)

func TestNormalizeEnvKey(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"uppercases and drops invalid characters", "db-url 1", "DBURL1"},
		{"keeps underscores", "a_b", "A_B"},
		{"already normal", "DATABASE_URL", "DATABASE_URL"},
		{"drops punctuation and symbols", "a.b/c:d=e", "ABCDE"},
		{"drops non-ascii letters", "clé_ü", "CL_"},
		{"empty", "", ""},
		{"only invalid characters", " -.", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeEnvKey(tc.in); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func envConfig(key, masked string) api.EnvConfig {
	return api.EnvConfig{ID: "e-" + key, Key: key, Masked: masked}
}

func TestEnvKeyExists(t *testing.T) {
	existing := []api.EnvConfig{envConfig("API_KEY", "****"), envConfig("DB_URL", "****")}
	tests := []struct {
		name     string
		key      string
		existing []api.EnvConfig
		want     bool
	}{
		{"present", "DB_URL", existing, true},
		{"absent", "OTHER", existing, false},
		{"case sensitive", "db_url", existing, false},
		{"empty key never exists", "", existing, false},
		{"empty list", "DB_URL", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := EnvKeyExists(tc.key, tc.existing); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHasEdgeSpace(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"", false},
		{"value", false},
		{"in side", false},
		{" lead", true},
		{"trail ", true},
		{"tab\t", true},
		{"line\n", true},
		{" ", true},
	}
	for _, tc := range tests {
		if got := HasEdgeSpace(tc.in); got != tc.want {
			t.Errorf("HasEdgeSpace(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
