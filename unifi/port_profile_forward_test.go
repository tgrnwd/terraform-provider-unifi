package unifi

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestResolveForward(t *testing.T) {
	tests := []struct {
		name           string
		apiForward     string
		currentForward types.String
		expected       string
	}{
		{
			name:           "api returns native, no prior state",
			apiForward:     "native",
			currentForward: types.StringNull(),
			expected:       "native",
		},
		{
			name:           "api returns all",
			apiForward:     "all",
			currentForward: types.StringNull(),
			expected:       "all",
		},
		{
			name:           "api returns empty, prior state was customize",
			apiForward:     "",
			currentForward: types.StringValue("customize"),
			expected:       "customize",
		},
		{
			name:           "api returns empty, prior state was disabled",
			apiForward:     "",
			currentForward: types.StringValue("disabled"),
			expected:       "disabled",
		},
		{
			name:           "api returns empty, no prior state defaults to native",
			apiForward:     "",
			currentForward: types.StringNull(),
			expected:       "native",
		},
		{
			name:           "api returns empty, unknown prior state defaults to native",
			apiForward:     "",
			currentForward: types.StringUnknown(),
			expected:       "native",
		},
		{
			name:           "api returns customize directly",
			apiForward:     "customize",
			currentForward: types.StringNull(),
			expected:       "customize",
		},
		{
			name:           "api returns value overrides prior state",
			apiForward:     "all",
			currentForward: types.StringValue("customize"),
			expected:       "all",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := resolveForward(tt.apiForward, tt.currentForward)
			if result != types.StringValue(tt.expected) {
				t.Errorf("resolveForward(%q, %v) = %v, want %v", tt.apiForward, tt.currentForward, result, types.StringValue(tt.expected))
			}
		})
	}
}