package muo

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The empty page is measured, not looked at.
//
// Both ways it went wrong are invisible in the code and obvious on screen: the
// paper stopped where the invitation's last line did, so the bottom half of the
// window was bare, and the invitation sat at the top of the page with all the room
// beneath it. Neither is a colour or a copy mistake, so neither can be caught by
// reading the widgets: the paper's own box and the invitation's are what these
// measure.

func findBox(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("%q was not found in the frame", label)
	}
	return r
}

// rgbOf is a theme colour as the pixel an opaque surface of it makes, which is
// what the tester's frame is made of.
func rgbOf(c ui.Color) color.RGBA {
	t := colorOfTheme(c)
	return color.RGBA{R: t.R, G: t.G, B: t.B, A: 0xff}
}

// TestEmptyPageFillsTheReadingArea checks that the paper is the reading area — the
// window less the side panels and the footer — at every size and in both
// appearances, and that the invitation is centred in it on both axes.
func TestEmptyPageFillsTheReadingArea(t *testing.T) {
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
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			useStateDir(t, t.TempDir())
			r := New()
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

			// The panel's own width is what the page gives up for it: the
			// panels are fixed now, so this is the whole of the page's loss.
			left := float32(0)
			if tc.library {
				left = leftPanelWidth
			}
			paper := findBox(t, tt, "Page")
			if paper.Y != 0 {
				t.Errorf("the paper starts %.1f below the top of the reading area", paper.Y)
			}
			if want := float32(tc.height) - footerHeight; paper.H != want {
				t.Errorf("the paper is %.1f tall, want %.1f: the reading area is the window less the footer", paper.H, want)
			}
			if want := float32(tc.width) - left; paper.W != want {
				t.Errorf("the paper is %.1f wide, want %.1f", paper.W, want)
			}
			if paper.X != left {
				t.Errorf("the paper starts at x=%.1f, want %.1f", paper.X, left)
			}

			block := findBox(t, tt, "Welcome")
			t.Logf("paper %v, invitation %v", paper, block)
			dx := (block.X + block.W/2) - (paper.X + paper.W/2)
			dy := (block.Y + block.H/2) - (paper.Y + paper.H/2)
			if absf(dx) > 1 || absf(dy) > 1 {
				t.Errorf("the invitation is %.1f by %.1f off the page's centre", dx, dy)
			}
		})
	}
}

// TestEmptyPageHasNoSeam walks one line of the page's margin from under the header
// to the window's foot and checks that it crosses the paper once and then the
// footer. A page that stops inside the window puts a third colour on that line —
// the window's own surface, which is what the seam was.
//
// The line is in the page's own margin, left of the invitation, so nothing the
// reader reads crosses it: only the paper, and the footer under it.
func TestEmptyPageHasNoSeam(t *testing.T) {
	const width, height = 1280, 1150
	for _, dark := range []bool{false, true} {
		useStateDir(t, t.TempDir())
		r := New()
		r.showLibrary = true
		tt := ui.NewTester(r.FrameView, width, height)
		tt.SetDark(dark)
		tt.Frame()
		tt.Frame()
		img := tt.Image()

		paper := findBox(t, tt, "Page")
		x := int(paper.X) + 8
		from, to := headerHeight+2, height
		paperColor, footerColor := rgbOf(palette(dark).paper), rgbOf(palette(dark).chrome)

		// The runs of one colour down that line, and how many lines each takes.
		var runs []color.RGBA
		var lines []int
		for y := from; y < to; y++ {
			c := img.RGBAAt(x, y)
			if len(runs) == 0 || !closeColor(c, runs[len(runs)-1], 1) {
				runs = append(runs, c)
				lines = append(lines, 0)
			}
			lines[len(lines)-1]++
		}

		if len(runs) < 2 {
			t.Fatalf("dark=%v: the page's margin crosses %d colours, want at least the paper and the footer: %v",
				dark, len(runs), runs)
		}
		if !closeColor(runs[0], paperColor, 2) {
			t.Errorf("dark=%v: the page is %v at its top, want the paper %v", dark, runs[0], paperColor)
		}
		if !closeColor(runs[len(runs)-1], footerColor, 2) {
			t.Errorf("dark=%v: the page's foot is %v, want the footer's %v", dark, runs[len(runs)-1], footerColor)
		}
		if lines[len(lines)-1] > footerHeight {
			t.Errorf("dark=%v: the footer takes %d lines, want at most %d", dark, lines[len(lines)-1], footerHeight)
		}
		// The paper runs to the footer but for the hairline that separates them,
		// which may fall on either side of the boundary.
		if room := to - from - footerHeight - 1; lines[0] < room {
			t.Errorf("dark=%v: the paper runs %d of %d lines before %v", dark, lines[0], room, runs[1:])
		}
		// Nothing but hairlines between the paper and the footer: a band of
		// anything else is the window showing through.
		for i := 1; i < len(runs)-1; i++ {
			if lines[i] > 1 {
				t.Errorf("dark=%v: %d lines of %v between the paper and the footer", dark, lines[i], runs[i])
			}
		}
	}
}
