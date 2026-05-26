package tui

import (
	"testing"
)

func TestThemeInitialization(t *testing.T) {
	tests := []struct {
		name     string
		envVal   string
		expected string
	}{
		{
			name:     "default theme when unset",
			envVal:   "",
			expected: "aura",
		},
		{
			name:     "valid theme set",
			envVal:   "dracula",
			expected: "dracula",
		},
		{
			name:     "invalid theme falls back to default",
			envVal:   "invalid_theme",
			expected: "aura",
		},
		{
			name:     "case insensitivity",
			envVal:   "DrAcUlA",
			expected: "dracula",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("JQI_THEME", tt.envVal)
			m := initialModel(nil, []byte("{}"))
			if m.activeTheme != tt.expected {
				t.Errorf("expected activeTheme to be %q, got %q", tt.expected, m.activeTheme)
			}
		})
	}
}
