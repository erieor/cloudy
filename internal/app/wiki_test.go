package app

import "testing"

// Wiki card covers request quantized pixel sizes so dragging the pane width
// does not miss the artwork cache on every frame.
func TestWikiCoverPx(t *testing.T) {
	cases := []struct {
		width float32
		want  int
	}{
		{-50, 200},
		{0, 200},
		{95, 200},
		{99.5, 200},
		{100, 200},
		{100.5, 300},
		{150, 300},
		{240, 300},
	}
	for _, tc := range cases {
		if got := wikiCoverPx(tc.width); got != tc.want {
			t.Errorf("wikiCoverPx(%v) = %d, want %d", tc.width, got, tc.want)
		}
	}
}
