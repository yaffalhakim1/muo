package muo

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The two-column table must not become cramped: short cells keep one line
// per cell, as they read today. The cap only ever bounds a column from
// above; a column whose text is narrower than the cap is sized by its text,
// so a cap change cannot squeeze a small table — this test holds that.
func TestTwoColumnTableNotCramped(t *testing.T) {
	src := "| Signal | Meaning |\n| --- | --- |\n" +
		"| Fl(2) 20s | Identity |\n| Fog signal | Backup |\n"
	for _, size := range [][2]int{{880, 774}, {640, 600}} {
		r := New()
		r.doc = &Document{Format: FormatMarkdown, Source: src, Title: "t.md"}
		r.showLibrary, r.showOutline = false, false
		tt := ui.NewTester(r.FrameView, size[0], size[1])
		tt.Frame()
		tt.Frame()
		for _, want := range []string{"Signal", "Meaning", "Fl(2) 20s", "Identity", "Fog signal", "Backup"} {
			rect, ok := tt.Find(want)
			if !ok {
				t.Errorf("window %d: %q is not on the page", size[0], want)
				continue
			}
			// One line of body text is about 28 DIP at the model's size; two
			// would be near 57. A header cell that wrapped means the table
			// was squeezed.
			if rect.H > 34 {
				t.Errorf("window %d: the cell %q is %.1f DIP tall, so it wrapped",
					size[0], want, rect.H)
			}
		}
	}
}

// A five-column table of long cells at the fix's cap: it stays inside the
// page (each column's share of the room), with the cells wrapped tall.
func TestFiveColumnTable(t *testing.T) {
	src := "| Alpha | Beta | Gamma | Delta | Epsilon |\n| --- | --- | --- | --- | --- |\n" +
		"| aa bb cc dd ee | ff gg hh ii jj | kk ll mm nn oo | pp qq rr ss tt | uu vv ww xx yy |\n"
	for _, size := range [][2]int{{880, 774}, {640, 600}} {
		r := New()
		r.doc = &Document{Format: FormatMarkdown, Source: src, Title: "t.md"}
		r.showLibrary, r.showOutline = false, false
		tt := ui.NewTester(r.FrameView, size[0], size[1])
		tt.Frame()
		tt.Frame()
		page := r.lastColumn
		right := page.X + page.W
		for _, want := range []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon"} {
			rect, ok := tt.Find(want)
			if !ok {
				t.Errorf("window %d: column %q vanished", size[0], want)
				continue
			}
			if rect.X+rect.W > right+0.5 {
				t.Errorf("window %d: column %q runs to %.1f, past the page's %.1f",
					size[0], want, rect.X+rect.W, right)
			}
		}
	}
}
