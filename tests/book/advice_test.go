package book_test

import (
	"testing"

	"github.com/craftbyte-dev/imposewright/book"
	"github.com/craftbyte-dev/imposewright/fold"
)

func TestAdviseNearestWholeCounts(t *testing.T) {
	a, err := book.Advise(184, book.Options{Scheme: lookup(t, "octavo")})
	if err != nil {
		t.Fatal(err)
	}
	if a.Blanks != 8 || a.Fewer == nil || a.More == nil {
		t.Fatalf("advice %+v", a)
	}
	if a.Fewer.Pages != 176 || a.Fewer.Signatures != 11 || a.More.Pages != 192 || a.More.Signatures != 12 {
		t.Errorf("fewer %+v, more %+v", a.Fewer, a.More)
	}
	odd := a.WithOddments
	if odd == nil || odd.Pages != 184 || odd.Signatures != 12 || len(odd.Oddments) != 2 {
		t.Fatalf("with oddments %+v", odd)
	}
	if odd.Oddments[0].Name != "quarto" || odd.Oddments[1].Name != "folio" {
		t.Errorf("oddments %s and %s", odd.Oddments[0].Name, odd.Oddments[1].Name)
	}
}

func TestAdviseWhenNothingIsBlank(t *testing.T) {
	a, err := book.Advise(192, book.Options{Scheme: lookup(t, "octavo")})
	if err != nil {
		t.Fatal(err)
	}
	if a.Blanks != 0 || a.Fewer != nil || a.More != nil || a.WithOddments != nil {
		t.Errorf("a full book needs no advice: %+v", a)
	}
}

func TestAdviseWithOddmentsAlreadyAllowed(t *testing.T) {
	opts := book.Options{Scheme: lookup(t, "octavo"), Oddments: []fold.Scheme{lookup(t, "quarto")}}
	a, err := book.Advise(186, opts)
	if err != nil {
		t.Fatal(err)
	}
	if a.WithOddments != nil {
		t.Error("the options already allow oddments, so there is nothing more to suggest")
	}
	if a.Fewer == nil || a.Fewer.Pages != 184 || a.More == nil || a.More.Pages != 192 {
		t.Errorf("fewer %+v, more %+v", a.Fewer, a.More)
	}
}

func TestAdviseSmallBooks(t *testing.T) {
	a, err := book.Advise(3, book.Options{Scheme: lookup(t, "folio")})
	if err != nil {
		t.Fatal(err)
	}
	if a.Fewer != nil {
		t.Errorf("there is no whole folio under four pages, got %+v", a.Fewer)
	}
	if a.More == nil || a.More.Pages != 4 || a.WithOddments != nil {
		t.Errorf("more %+v, with oddments %+v", a.More, a.WithOddments)
	}
	if _, err := book.Advise(0, book.Options{Scheme: lookup(t, "folio")}); err == nil {
		t.Error("no pages should be refused")
	}
}
