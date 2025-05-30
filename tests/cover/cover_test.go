package cover_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/cover"
	"github.com/craftbyte-dev/imposewright/paper"
	"github.com/craftbyte-dev/imposewright/units"
)

func perfect() cover.Spec {
	return cover.Spec{
		Binding:   book.Gathered,
		Trim:      units.Size{Width: 156, Height: 234},
		Bleed:     3,
		Pages:     192,
		Stock:     paper.Stock{Caliper: 0.135},
		Allowance: cover.DefaultAllowance,
		Hinge:     cover.DefaultHinge,
	}
}

func near(t *testing.T, what string, got, want units.Length) {
	t.Helper()
	if !units.Near(got, want) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestPerfectBoundCover(t *testing.T) {
	c, err := cover.Make(perfect())
	if err != nil {
		t.Fatal(err)
	}
	near(t, "thickness", c.Thickness, 12.96)
	near(t, "spine", c.Spine, 13.46)
	if !c.Size.Equal(units.Size{Width: 331.46, Height: 240}) {
		t.Errorf("flat size %v", c.Size)
	}
	names := []string{"bleed", "back cover", "spine", "front cover", "bleed"}
	if len(c.Panels) != len(names) {
		t.Fatalf("%d panels", len(c.Panels))
	}
	at := units.Length(0)
	for i, p := range c.Panels {
		if p.Name != names[i] || !units.Near(p.From, at) {
			t.Errorf("panel %d is %s from %v, want %s from %v", i, p.Name, p.From, names[i], at)
		}
		at = p.To
	}
	near(t, "right edge", at, c.Size.Width)
	want := []units.Length{153, 159, 172.46, 178.46}
	for i, x := range c.Scores {
		near(t, "score", x, want[i])
	}
	if !strings.Contains(c.Describe(), "text block 12.96mm and 0.5mm allowance") {
		t.Errorf("Describe = %q", c.Describe())
	}
}

func TestNoHingeScores(t *testing.T) {
	s := perfect()
	s.Hinge = 0
	c, _ := cover.Make(s)
	if len(c.Scores) != 2 {
		t.Errorf("without hinges only the spine is scored: %v", c.Scores)
	}
}

func TestSaddleCoverHasNoSpine(t *testing.T) {
	s := perfect()
	s.Binding = book.Nested
	s.Stock = paper.Stock{}
	c, err := cover.Make(s)
	if err != nil {
		t.Fatal(err)
	}
	if c.Spine != 0 || len(c.Panels) != 4 || len(c.Scores) != 1 {
		t.Errorf("saddle cover: spine %v, %d panels, scores %v", c.Spine, len(c.Panels), c.Scores)
	}
	near(t, "score", c.Scores[0], 159)
	near(t, "width", c.Size.Width, 318)
	if !strings.Contains(c.Describe(), "no flat spine") {
		t.Errorf("Describe = %q", c.Describe())
	}
}

func TestCoverRefuses(t *testing.T) {
	cases := map[string]func(*cover.Spec){
		"give the stock":     func(s *cover.Spec) { s.Stock = paper.Stock{} },
		"trimmed page size":  func(s *cover.Spec) { s.Trim = units.Size{} },
		"cannot be negative": func(s *cover.Spec) { s.Hinge = -1 },
	}
	for want, change := range cases {
		s := perfect()
		change(&s)
		if _, err := cover.Make(s); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Make = %v, want %q", err, want)
		}
	}
}
