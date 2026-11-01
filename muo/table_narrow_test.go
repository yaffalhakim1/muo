package muo

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A narrow window is where the table used to break: the column cap and the
// window fight, and a word wraps mid-word instead of the table scrolling.
// The cap now follows the window, so the header's words must all be on the
// page, unbroken.
func TestTableFitsANarrowWindow(t *testing.T) {
	src := "| Surface | Background | Ink | Ratio |\n| --- | --- | --- | --- |\n" +
		"| Light | #faf8f5 | #1f1d1b | 13:1 |\n| Dark | #1a1a1c | #cdc8c2 | 9:1 |\n"

	r := New()
	r.doc = &Document{Format: FormatMarkdown, Source: src, Title: "t.md"}
	r.showLibrary, r.showOutline = false, false
	tt := ui.NewTester(r.FrameView, 560, 500)
	tt.Frame()

	// Every header word must be present and on one line: a wrapped word is
	// either missing (broken mid-word) or twice as tall as one line.
	page := r.lastColumn
	for _, want := range []string{"Surface", "Background", "Ink", "Ratio"} {
		rect, ok := tt.Find(want)
		if !ok {
			t.Errorf("%q wrapped at a 560 pt window", want)
			continue
		}
		if rect.H > 34 {
			t.Errorf("%q is %.1f DIP tall at a 560 pt window, so it wrapped", want, rect.H)
		}
		if rect.X+rect.W > page.X+page.W+0.5 {
			t.Errorf("%q runs to %.1f, past the page's %.1f", want, rect.X+rect.W, page.X+page.W)
		}
	}
}
