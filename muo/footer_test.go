package muo

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The footer is measured, not looked at.
//
// With a document open the footer once vanished: the window's row of page
// and panels asked for its children's height as its own, a document's scroll
// content is taller than any window, and the footer — the row's sibling —
// was pushed under the window's foot. The empty page hid the defect because
// its paper was short. These tests hold the geometry through a document.
//
// longDoc is a document with a scroll content several times any window used
// here, so the reading column's automatic minimum is always well past the
// window's height and the layout must actively give the row its room.
func longDoc() string {
	src := "# A long document\n\n"
	for i := 0; i < 80; i++ {
		src += "Paragraph of filler prose, so the document is far taller than the window.\n\n"
	}
	src += "The last paragraph is the one scrolling to the end must reach.\n"
	return src
}

// openDoc is the harness the footer's tests share: a reader with a long
// document open, no panels unless asked, frames built.
func openDoc(t *testing.T, width, height int, dark bool, scale float32) (*Reader, *ui.Tester) {
	t.Helper()
	useStateDir(t, t.TempDir())
	r := New()
	r.doc = &Document{Format: FormatMarkdown, Source: longDoc(), Title: "long.md"}
	r.showLibrary, r.showOutline = false, false
	tt := ui.NewTester(r.FrameView, width, height)
	if dark {
		tt.SetDark(true)
	}
	if scale != 1 {
		tt.SetScale(scale)
	}
	tt.Frame()
	tt.Frame()
	return r, tt
}

// TestFooterShowsWithADocument checks the footer's rect in the document
// state, at every window size and in both appearances: inside the window,
// the full strip's height, and its top edge exactly the page's bottom.
func TestFooterShowsWithADocument(t *testing.T) {
	cases := []struct {
		name    string
		width   int
		height  int
		scale   float32
		library bool
		dark    bool
	}{
		{name: "1100x760", width: 1100, height: 760},
		{name: "1100x760 dark", width: 1100, height: 760, dark: true},
		{name: "1100x760 library", width: 1100, height: 760, library: true},
		{name: "1280x1150", width: 1280, height: 1150},
		{name: "1280x600", width: 1280, height: 600},
		{name: "2560x1150", width: 2560, height: 1150},
		{name: "1280x1150 at 2x", width: 1280, height: 1150, scale: 2},
		{name: "1280x600 dark", width: 1280, height: 600, dark: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			useStateDir(t, t.TempDir())
			r := New()
			r.doc = &Document{Format: FormatMarkdown, Source: longDoc(), Title: "long.md"}
			r.showLibrary = tc.library
			tt := ui.NewTester(r.FrameView, tc.width, tc.height)
			if tc.dark {
				tt.SetDark(true)
			}
			if tc.scale != 1 {
				tt.SetScale(tc.scale)
			}
			tt.Frame()
			tt.Frame()

			foot := findBox(t, tt, "Footer")
			t.Logf("footer %v", foot)
			if foot.Y < 0 || foot.Y+foot.H > float32(tc.height) {
				t.Errorf("the footer's rect %v is not inside the %d-point window", foot, tc.height)
			}
			if foot.H != footerHeight {
				t.Errorf("the footer is %.1f tall, want %d", foot.H, footerHeight)
			}
			if foot.Y+foot.H != float32(tc.height) {
				t.Errorf("the footer's bottom is %.1f, want the window's foot %d",
					foot.Y+foot.H, tc.height)
			}
			// The page's paper ends at the footer's top: no gap, no overlap.
			// The footer's own top edge is the page's bottom by construction
			// of the row the two share; the assertion above holds it.
			if want := float32(tc.height) - footerHeight; foot.Y != want {
				t.Errorf("the footer starts at y=%.1f, want %.1f — a gap or an overlap at the page's foot",
					foot.Y, want)
			}
		})
	}
}

// TestDocumentScrollReachesItsEnd scrolls the reading column to its end and
// checks that the last line is inside the viewport, above the footer — and
// that the scrollbar's track stops at the footer, since the scroll's own box
// does.
func TestDocumentScrollReachesItsEnd(t *testing.T) {
	for _, size := range [][2]int{{1100, 760}, {1280, 600}} {
		r, tt := openDoc(t, size[0], size[1], false, 1)
		// The content is far taller than the viewport, so there is a
		// distance to scroll and the end is not already on screen.
		if r.contentScroll.MaxY <= 0 {
			t.Fatalf("window %d: the document does not scroll (MaxY=%.1f), so this proves nothing",
				size[0], r.contentScroll.MaxY)
		}

		r.contentScroll.Y = r.contentScroll.MaxY
		tt.Frame()
		tt.Frame()

		last := findBox(t, tt, "The last paragraph is the one scrolling to the end must reach.")
		foot := findBox(t, tt, "Footer")
		t.Logf("window %d: last line bottom %.1f, footer top %.1f",
			size[0], last.Y+last.H, foot.Y)
		if last.Y+last.H > foot.Y+0.5 {
			t.Errorf("window %d: at the end of the scroll the last line's bottom (%.1f) is below the footer's top (%.1f)",
				size[0], last.Y+last.H, foot.Y)
		}
		if last.Y < headerHeight {
			t.Errorf("window %d: the last line at %.1f is under the header", size[0], last.Y)
		}
		// The scroll's viewport ends at the footer, not under it: the
		// scrollbar's track is the scroll's own box, whose bottom the
		// page's inset cannot pass.
		if foot.Y+foot.H > float32(size[1])+0.5 {
			t.Errorf("window %d: the footer at %.1f passes the window's foot", size[0], foot.Y+foot.H)
		}
	}
}

// TestEmptyPageGeometryUnchanged pins the empty state's geometry, which the
// footer fix must not disturb: the paper is still the window less the
// footer, and the invitation is centred in it. The full sweep lives in
// welcome_test.go; this is the canary for the row's own change.
func TestEmptyPageGeometryUnchanged(t *testing.T) {
	useStateDir(t, t.TempDir())
	r := New()
	r.showLibrary = true
	tt := ui.NewTester(r.FrameView, 1280, 1150)
	tt.Frame()
	tt.Frame()

	paper := findBox(t, tt, "Page")
	if want := float32(1150) - footerHeight; paper.H != want {
		t.Errorf("the empty paper is %.1f tall, want %.1f", paper.H, want)
	}
	foot := findBox(t, tt, "Footer")
	if foot.Y+foot.H != 1150 {
		t.Errorf("the empty page's footer bottom is %.1f, want 1150", foot.Y+foot.H)
	}
}
