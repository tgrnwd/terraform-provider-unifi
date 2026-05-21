package unifi

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNormalizeMacFilterList(t *testing.T) {
	result := normalizeMacFilterList(0)
	if result.IsNull() {
		t.Error("normalizeMacFilterList returned null set, expected empty set to prevent drift")
	}
	var elements []types.String
	result.ElementsAs(nil, &elements, false)
	if len(elements) != 0 {
		t.Errorf("normalizeMacFilterList expected 0 elements, got %d", len(elements))
	}
}

func TestNormalizeMacFilterListPanicsWithEntries(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Error("normalizeMacFilterList should panic when called with count > 0")
		}
	}()
	normalizeMacFilterList(5)
}