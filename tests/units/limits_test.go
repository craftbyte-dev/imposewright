package units_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/units"
)

// Found by fuzzing: a number a float64 can hold overflowed to infinity
// once it was turned from inches into millimetres.
func TestHugeLengthsAreRefused(t *testing.T) {
	for _, text := range []string{"1e308in", "1e308p", "1e306pt", "100.001m", "100001mm"} {
		_, err := units.ParseLength(text)
		if err == nil {
			t.Errorf("ParseLength(%q) should fail", text)
		}
	}
	for _, text := range []string{"1e308in", "100001mm"} {
		if _, err := units.ParseLength(text); err == nil || !strings.Contains(err.Error(), "longer than 100000mm") {
			t.Errorf("ParseLength(%q) = %v", text, err)
		}
	}
	if l, err := units.ParseLength("100000mm"); err != nil || l != units.Longest {
		t.Errorf("the longest length itself is allowed: %v, %v", l, err)
	}
	if _, err := units.ParseSize("1e300x2in"); err == nil {
		t.Error("ParseSize should refuse an overflowing width")
	}
}
