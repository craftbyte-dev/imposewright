package fold_test

import (
	"testing"

	"github.com/craftbyte-dev/imposewright/fold"
)

func FuzzParseScheme(f *testing.F) {
	for _, seed := range []string{"octavo", "4x2 VHV", "4x2 vhv", "8x4 VHVHV", "2x1 V", "3x1 V", "4096x4096 VHVHVHVHVHVHVHVHVHVHVHVH", "1x1 V"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		s, err := fold.ParseScheme(text)
		if err != nil {
			return
		}
		l, err := fold.Fold(s)
		if err != nil {
			t.Fatalf("%q parsed but does not fold: %v", text, err)
		}
		seen := map[int]bool{}
		for _, p := range l.Placements {
			if seen[p.Page] {
				t.Fatalf("%q: page %d twice", text, p.Page)
			}
			seen[p.Page] = true
		}
		if len(seen) != s.Pages() {
			t.Fatalf("%q: %d of %d pages", text, len(seen), s.Pages())
		}
	})
}
