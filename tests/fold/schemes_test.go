package fold_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/fold"
)

func TestBuiltinSchemesFold(t *testing.T) {
	last := 0
	for _, s := range fold.Schemes() {
		if s.Pages() < last {
			t.Errorf("Schemes is not in page order at %s", s.Name)
		}
		last = s.Pages()
		if _, err := fold.Fold(s); err != nil {
			t.Errorf("%s: %v", s.Name, err)
		}
	}
	if len(fold.Schemes()) < 6 {
		t.Errorf("expected at least six built in schemes, got %d", len(fold.Schemes()))
	}
}

func TestLookupByTradeName(t *testing.T) {
	cases := map[string]string{
		"octavo": "octavo",
		"8vo":    "octavo",
		"16PP":   "octavo",
		" 4to ":  "quarto",
		"4pp":    "folio",
		"16mo":   "sixteenmo",
		"32pp":   "sixteenmo",
	}
	for in, want := range cases {
		s, ok := fold.Lookup(in)
		if !ok || s.Name != want {
			t.Errorf("Lookup(%q) = %v, %v; want %s", in, s.Name, ok, want)
		}
	}
	if _, ok := fold.Lookup("duodecimo"); ok {
		t.Error("Lookup should not find a scheme it does not have")
	}
}

func TestLookupReturnsACopy(t *testing.T) {
	s, _ := fold.Lookup("octavo")
	s.Folds[0] = fold.Horizontal
	again, _ := fold.Lookup("octavo")
	if again.Folds[0] != fold.Vertical {
		t.Fatal("changing a looked up scheme changed the built in one")
	}
}

func TestParseSchemeWrittenOut(t *testing.T) {
	s, err := fold.ParseScheme("4x2 VHV")
	if err != nil {
		t.Fatal(err)
	}
	octavo, _ := fold.Lookup("octavo")
	a, _ := fold.Fold(s)
	b, _ := fold.Fold(octavo)
	if !reflect.DeepEqual(a.Grid(fold.Back), b.Grid(fold.Back)) {
		t.Error("4x2 VHV should fold like an octavo")
	}
	s, err = fold.ParseScheme("8X4 VH V H V")
	if err != nil {
		t.Fatal(err)
	}
	if s.Pages() != 64 || len(s.Folds) != 5 {
		t.Errorf("8x4 with five folds: %d pages, %d folds", s.Pages(), len(s.Folds))
	}
	if s, err := fold.ParseScheme("quarto"); err != nil || s.Name != "quarto" {
		t.Errorf("ParseScheme(quarto) = %v, %v", s.Name, err)
	}
}

func TestParseSchemeRefuses(t *testing.T) {
	cases := map[string]string{
		"duodecimo": "not a known scheme",
		"4by2 VHV":  "columns x rows",
		"4xtwo VHV": "whole numbers",
		"4x2 VHZ":   "not V, H, v or h",
		"4x2 VH":    "leave 2x1",
		"4x2 HHV":   "halves 1 rows",
		"":          "not a known scheme",
	}
	for in, want := range cases {
		_, err := fold.ParseScheme(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParseScheme(%q) = %v, want an error about %q", in, err, want)
		}
	}
}

func TestForPages(t *testing.T) {
	for pages, want := range map[int]string{4: "folio", 8: "quarto", 16: "octavo", 32: "sixteenmo"} {
		s, err := fold.ForPages(pages)
		if err != nil || s.Name != want {
			t.Errorf("ForPages(%d) = %s, %v; want %s", pages, s.Name, err, want)
		}
	}
	if _, err := fold.ForPages(12); err == nil {
		t.Error("there is no built in twelve page scheme yet")
	}
}

func TestChart(t *testing.T) {
	s, _ := fold.Lookup("octavo")
	l, _ := fold.Fold(s)
	want := strings.Join([]string{
		"octavo, 16 pages",
		"outer forme (back)",
		"   5^  12^   9^   8^",
		"   4   13   16    1",
		"inner forme (front)",
		"   7^  10^  11^   6^",
		"   2   15   14    3",
		"",
	}, "\n")
	if got := l.Chart(); got != want {
		t.Errorf("Chart:\n%s\nwant:\n%s", got, want)
	}
	unnamed, _ := fold.Fold(scheme(2, 1, V))
	if first := strings.SplitN(unnamed.Chart(), "\n", 2)[0]; first != "2x1 V, 4 pages" {
		t.Errorf("an unnamed scheme should be charted by its folds, got %q", first)
	}
}
