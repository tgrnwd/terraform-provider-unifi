package unifi

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestWpaMode(t *testing.T) {
	tests := []struct {
		name          string
		wpa3Support   types.Bool
		wpa3Transition types.Bool
		expected      string
	}{
		{
			name:          "wpa3 only",
			wpa3Support:   types.BoolValue(true),
			wpa3Transition: types.BoolValue(false),
			expected:      "wpa3",
		},
		{
			name:          "wpa3 transition",
			wpa3Support:   types.BoolValue(true),
			wpa3Transition: types.BoolValue(true),
			expected:      "wpa2",
		},
		{
			name:          "wpa2 default",
			wpa3Support:   types.BoolValue(false),
			wpa3Transition: types.BoolValue(false),
			expected:      "wpa2",
		},
		{
			name:          "null values default to wpa2",
			wpa3Support:   types.BoolNull(),
			wpa3Transition: types.BoolNull(),
			expected:      "wpa2",
		},
		{
			name:          "unknown values default to wpa2",
			wpa3Support:   types.BoolUnknown(),
			wpa3Transition: types.BoolUnknown(),
			expected:      "wpa2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := wpaMode(tt.wpa3Support, tt.wpa3Transition)
			if result != tt.expected {
				t.Errorf("wpaMode(%v, %v) = %q, want %q", tt.wpa3Support, tt.wpa3Transition, result, tt.expected)
			}
		})
	}
}