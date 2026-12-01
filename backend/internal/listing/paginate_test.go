package listing

import (
	"math"
	"testing"
)

func TestTotalPagesMaxInt(t *testing.T) {
	got := totalPages(math.MaxInt, 2)
	want := 1 + (math.MaxInt-1)/2
	if got != want {
		t.Fatalf("got %d want %d", got, want)
	}
}

func TestPageBoundsBasic(t *testing.T) {
	start, end := pageBounds(5, 2, 2)
	if start != 2 || end != 4 {
		t.Fatalf("got [%d,%d)", start, end)
	}
	start, end = pageBounds(5, 3, 2)
	if start != 4 || end != 5 {
		t.Fatalf("partial last page got [%d,%d)", start, end)
	}
	start, end = pageBounds(5, 4, 2)
	if start != 0 || end != 0 {
		t.Fatalf("out of range got [%d,%d)", start, end)
	}
}
