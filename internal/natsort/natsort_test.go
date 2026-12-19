package natsort

import (
	"slices"
	"testing"
)

func TestLess(t *testing.T) {
	names := []string{"p10.jpg", "P2.jpg", "p1.jpg", "p01.jpg", "capa.jpg", "p2a.jpg", "p100.jpg"}
	slices.SortFunc(names, func(a, b string) int {
		if Less(a, b) {
			return -1
		}
		if Less(b, a) {
			return 1
		}
		return 0
	})
	want := []string{"capa.jpg", "p1.jpg", "p01.jpg", "P2.jpg", "p2a.jpg", "p10.jpg", "p100.jpg"}
	if !slices.Equal(names, want) {
		t.Fatalf("ordem = %v, quer %v", names, want)
	}
}
