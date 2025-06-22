package fold_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/fold"
)

func TestHugeSheetsAreRefused(t *testing.T) {
	for _, text := range []string{"16x8 VHVHVHV", "4096x4096 VHVHVHVHVHVHVHVHVHVHVHVH", "128x1 VVVVVVV"} {
		_, err := fold.ParseScheme(text)
		if err == nil || !strings.Contains(err.Error(), "no folder takes more than 64 pages a side") {
			t.Errorf("ParseScheme(%q) = %v", text, err)
		}
	}
	if _, err := fold.ParseScheme("8x8 HVHVHV"); err != nil {
		t.Errorf("a 128 page signature is the largest allowed: %v", err)
	}
}
