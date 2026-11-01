package muo

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Icon centering is checked by ink, not by intent: the tester draws a frame and
// these read where the non-background pixels actually land, so an icon that is
// off by a pixel or two inside its button is a failure rather than a hunch.
//
// It is worth checking because the failure is invisible in code and obvious on
// screen: a stroke drawn on a half-pixel grid, or a viewBox whose shapes do not
// sit on its centre, reads as a smudge that is "almost right" and never
// resolves.

// inkBox returns the bounding box of pixels that differ from the frame's own
// background, inside a region.
func inkBox(img *image.RGBA, r ui.Rect) (image.Rectangle, bool) {
	bg := img.RGBAAt(int(r.X)+1, int(r.Y)+1)
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1, -1
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			c := img.RGBAAt(x, y)
			if !closeColor(c, bg, 6) {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		return image.Rectangle{}, false
	}
	return image.Rect(minX, minY, maxX+1, maxY+1), true
}

func closeColor(a, b color.RGBA, tolerance int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x) - int(y)
		}
		return int(y) - int(x)
	}
	return d(a.R, b.R) <= tolerance && d(a.G, b.G) <= tolerance && d(a.B, b.B) <= tolerance
}

// darkBox is the bounding box of the mark's ink in an app icon: pixels the plate
// paints over, that are far darker than any plate gradient. The plate is opaque
// and graded, so opacity is what separates it from the shadow behind it, and
// luminance is what separates it from the mark.
func darkBox(img *image.RGBA, r ui.Rect) (image.Rectangle, bool) {
	minX, minY, maxX, maxY := 1<<30, 1<<30, -1, -1
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			c := img.RGBAAt(x, y)
			if c.A < 0xff {
				continue
			}
			if (int(c.R)*299+int(c.G)*587+int(c.B)*114)/1000 > 150 {
				continue
			}
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if maxX < 0 {
		return image.Rectangle{}, false
	}
	return image.Rect(minX, minY, maxX+1, maxY+1), true
}

// TestAppIconIsCentered checks the app's own icon, which no other test looks at:
// the mark inside its plate has even margins on every side, at every size the
// generator writes. The icon is drawn rather than laid out, so a transform that
// drifts shows up nowhere but in the image.
func TestAppIconIsCentered(t *testing.T) {
	for _, n := range []int{1024, 256, 64, 32, 16} {
		ra, err := os.Open(filepath.Join("..", "assets", fmt.Sprintf("icon-%d.png", n)))
		if err != nil {
			t.Fatalf("icon-%d: %v", n, err)
		}
		src, err := png.Decode(ra)
		ra.Close()
		if err != nil {
			t.Fatalf("icon-%d: %v", n, err)
		}
		img := image.NewRGBA(src.Bounds())
		draw.Draw(img, img.Bounds(), src, image.Point{}, draw.Src)

		// The plate, as assets/gen-icon.go lays it out: Apple's 824 of 1024, and
		// nearly the whole canvas at the sizes a taskbar shows.
		s := float32(n) / 1024
		plate := float32(100)
		side := float32(824)
		if n <= 64 {
			plate, side = 8, 1024-16
		}
		plate *= s
		side *= s

		box, ok := darkBox(img, ui.Rect{X: plate, Y: plate, W: side, H: side})
		if !ok {
			t.Fatalf("icon-%d drew no mark", n)
		}
		left := float32(box.Min.X) - plate
		right := plate + side - float32(box.Max.X)
		top := float32(box.Min.Y) - plate
		bottom := plate + side - float32(box.Max.Y)
		t.Logf("icon-%3d: plate %.0f, mark %v; margins l%.1f r%.1f t%.1f b%.1f",
			n, side, box, left, right, top, bottom)

		// A pixel of rounding, or one percent on the large sizes, is how far the
		// mark may sit off the plate's centre. It was 10% of the plate to the
		// right and a little high before, which is what this catches.
		tolerance := max(1.5, 0.01*side)
		if d := absf(left - right); d > tolerance {
			t.Errorf("icon-%d: the mark is %.1f px off centre horizontally (l%.1f r%.1f)", n, left-right, left, right)
		}
		if d := absf(top - bottom); d > tolerance {
			t.Errorf("icon-%d: the mark is %.1f px off centre vertically (t%.1f b%.1f)", n, top-bottom, top, bottom)
		}
	}
}

func absf(f float32) float32 {
	if f < 0 {
		return -f
	}
	return f
}

// TestSidebarToggleIconIsCentered checks the icon the app draws inside a fixed-size\r\n// button: the library toggle in the title bar.
func TestLibraryToggleIconIsCentered(t *testing.T) {
	r := New()
	r.showLibrary = true
	r.OpenIn(writeTemp(t, "s.md", []byte("# T\n\nText.\n")))
	tt := ui.NewTester(r.FrameView, 1100, 760)
	tt.Frame()
	tt.Frame()

	button, ok := tt.Find("Hide Files")
	if !ok {
		t.Fatal("the library toggle was not found")
	}
	box, ok := inkBox(tt.Image(), button)
	if !ok {
		t.Fatal("the library toggle drew nothing")
	}
	// The button's own box, in device pixels: the tester renders at 1x.
	offX := float32(box.Min.X+box.Max.X)/2 - (button.X + button.W/2)
	offY := float32(box.Min.Y+box.Max.Y)/2 - (button.Y + button.H/2)
	t.Logf("toggle %.0fx%.0f at (%.0f,%.0f); ink %v; offset (%.1f, %.1f)",
		button.W, button.H, button.X, button.Y, box, offX, offY)
	if offX > 1.5 || offX < -1.5 {
		t.Errorf("the icon is %.1f DIPs off centre horizontally", offX)
	}
	if offY > 1.5 || offY < -1.5 {
		t.Errorf("the icon is %.1f DIPs off centre vertically", offY)
	}
}

// TestTitleRowIconsAreCentered checks the two borderless commands beside the
// readout: they are drawn with no face of their own, so a stray border would
// show up as ink at the very edge of the button.
//
// The sidebar is hidden for this, so that the title bar's Reading Settings
// button is the only element with that name: the sidebar's own item carries
// the same label, and the same command in two places should read the same.
func TestTitleRowIconsAreCentered(t *testing.T) {
	r := New()
	r.OpenIn(writeTemp(t, "s.md", []byte("# T\n\nText.\n")))
	r.showOutline = false
	tt := ui.NewTester(r.FrameView, 1100, 760)
	tt.Frame()
	tt.Frame()

	for _, label := range []string{"Find in Document", "Reading Settings"} {
		button, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%q was not found", label)
		}
		if button.Y > titleBarHeight {
			t.Fatalf("%q was found outside the title bar, at y=%.0f", label, button.Y)
		}
		box, ok := inkBox(tt.Image(), button)
		if !ok {
			t.Fatalf("%q drew nothing", label)
		}
		offX := float32(box.Min.X+box.Max.X)/2 - (button.X + button.W/2)
		offY := float32(box.Min.Y+box.Max.Y)/2 - (button.Y + button.H/2)
		t.Logf("%-20s %.0fx%.0f; ink %dx%d; offset (%.1f, %.1f)",
			label, button.W, button.H, box.Dx(), box.Dy(), offX, offY)
		if offX > 1.5 || offX < -1.5 {
			t.Errorf("%q is %.1f DIPs off centre horizontally", label, offX)
		}
		if offY > 1.5 || offY < -1.5 {
			t.Errorf("%q is %.1f DIPs off centre vertically", label, offY)
		}
	}
}
