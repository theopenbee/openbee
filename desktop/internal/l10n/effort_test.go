package l10n

import "testing"

func TestEffortLabel(t *testing.T) {
	tests := []struct{ level, en, zh string }{
		{"off", "Off", "关闭"},
		{"none", "Off", "关闭"},
		{"minimal", "Minimal", "极低"},
		{"low", "Low", "低"},
		{"medium", "Medium", "中"},
		{"high", "High", "高"},
		{"xhigh", "Extra high", "很高"},
		{"max", "Max", "最高"},
		{"ultra-think", "ultra-think", "ultra-think"},
		{"High", "High", "High"},
	}
	for _, tc := range tests {
		t.Run(tc.level, func(t *testing.T) {
			if got := EffortLabel(tc.level); got != tc.en {
				t.Fatalf("EffortLabel(%q) = %q, want %q", tc.level, got, tc.en)
			}
		})
	}
	t.Setenv("MYGO_LOCALE", "zh")
	for _, tc := range tests {
		if got := EffortLabel(tc.level); got != tc.zh {
			t.Fatalf("EffortLabel(%q) in Chinese = %q, want %q", tc.level, got, tc.zh)
		}
	}
}
