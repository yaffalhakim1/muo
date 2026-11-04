package muo

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Snapshots for design work: MUO_SHOTS=1 go test ./muo -run TestShots renders
// each state of the window to shots/, so a change can be looked at rather than
// imagined.
func TestShots(t *testing.T) {
	if os.Getenv("MUO_SHOTS") == "" {
		t.Skip("set MUO_SHOTS=1 to render the window to shots/")
	}
	dir := filepath.Join("..", "shots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	sample, err := filepath.Abs(filepath.Join("..", "sample.md"))
	if err != nil {
		t.Fatal(err)
	}
	// The kitchen-sink document, so the shots cover every block rather than the
	// handful the sample happens to use.
	all := filepath.Join(dir, "all-blocks.md")
	if err := os.WriteFile(all, []byte(everyBlock), 0o644); err != nil {
		t.Fatal(err)
	}
	// A document with one of each callout, so their tints and labels can be
	// looked at rather than inferred from the text tree.
	callouts := filepath.Join(dir, "callouts.md")
	if err := os.WriteFile(callouts, []byte(everyCallout), 0o644); err != nil {
		t.Fatal(err)
	}

	type shot struct {
		name   string
		setup  func(r *Reader)
		dark   bool
		width  int
		height int
		// scale is the display's, for the shots that check what a Retina window
		// draws: the tester renders device pixels, so the image is scaled.
		scale float32
	}
	shots := []shot{
		{name: "empty-light", width: 1100, height: 760},
		{name: "empty-dark", width: 1100, height: 760, dark: true},
		// The empty page at the sizes a reader actually gives it: wider than the
		// design's own shot, tall enough that the invitation's centring shows,
		// short enough that it has to give, and at 2x, which is where a page that
		// stops short of the window's foot is most obvious.
		{name: "empty-wide-light", width: 1440, height: 860},
		{name: "empty-wide-dark", width: 1440, height: 860, dark: true},
		{name: "empty-tall-light", width: 1280, height: 1150},
		{name: "empty-tall-dark", width: 1280, height: 1150, dark: true},
		{name: "empty-tall-2x", width: 1280, height: 1150, scale: 2},
		{name: "empty-short-light", width: 1280, height: 600},
		{name: "empty-library-light", width: 1100, height: 760, setup: func(r *Reader) {
			r.showLibrary = true
		}},
		{name: "doc-light", width: 1100, height: 760, setup: func(r *Reader) { r.OpenIn(sample) }},
		{name: "doc-wide-light", width: 1440, height: 860, setup: func(r *Reader) { r.OpenIn(sample) }},
		{name: "doc-wide-dark", width: 1440, height: 860, dark: true, setup: func(r *Reader) { r.OpenIn(sample) }},
		// The landing page's hero and proof shots. These carry the files pane,
		// because the pane is what makes the frame read as this reader rather
		// than as any page of text: a hero of an empty left third is a blank
		// band, which is the fault a product shot exists to avoid.
		{name: "hero-light", width: 1440, height: 900, setup: func(r *Reader) {
			r.OpenIn(sample)
			r.showLibrary = true
		}},
		{name: "hero-dark", width: 1440, height: 900, dark: true, setup: func(r *Reader) {
			r.OpenIn(sample)
			r.showLibrary = true
		}},
		{name: "hero-panes-light", width: 1440, height: 900, setup: func(r *Reader) {
			r.OpenIn(sample)
			r.showLibrary = true
			r.showOutline = true
		}},
		{name: "doc-dark", width: 1100, height: 760, dark: true, setup: func(r *Reader) { r.OpenIn(sample) }},
		{name: "blocks-light", width: 1100, height: 1500, setup: func(r *Reader) { r.OpenIn(all) }},
		{name: "blocks-dark", width: 1100, height: 1500, dark: true, setup: func(r *Reader) { r.OpenIn(all) }},
		{name: "settings-light", width: 1100, height: 760, setup: func(r *Reader) {
			r.OpenIn(sample)
			r.settings = true
		}},
		{name: "settings-dark", width: 1100, height: 760, dark: true, setup: func(r *Reader) {
			r.OpenIn(sample)
			r.settings = true
		}},
		{name: "find-light", width: 1100, height: 760, setup: func(r *Reader) {
			r.OpenIn(sample)
			r.setFinding(true)
			r.query = "measure"
		}},
		{name: "zen-light", width: 1100, height: 760, setup: func(r *Reader) {
			r.OpenIn(sample)
			r.zen = true
		}},
		{name: "callouts-light", width: 900, height: 900, setup: func(r *Reader) { r.OpenIn(callouts) }},
		{name: "callouts-dark", width: 900, height: 900, dark: true, setup: func(r *Reader) { r.OpenIn(callouts) }},
		{name: "narrow-light", width: 720, height: 620, setup: func(r *Reader) { r.OpenIn(sample) }},
		// The same page with the chrome set in the body's own face: Typora's
		// serif theme. Rendered side by side with the default so the choice
		// between a book with a contents page and an app showing a document is
		// made by looking rather than by argument.
		{name: "doc-wide-light-newsreader", width: 1440, height: 860, setup: func(r *Reader) { r.OpenIn(sample) }},
		{name: "doc-wide-dark-newsreader", width: 1440, height: 860, dark: true, setup: func(r *Reader) { r.OpenIn(sample) }},
		// The sample scrolled to its table, which is the block whose column cap
		// depends on the face: a sans wraps it mid-word where the serif did not.
		{name: "table-light", width: 1100, height: 760, setup: func(r *Reader) {
			r.OpenIn(sample)
		}},
	}

	for _, s := range shots {
		r := New()
		r.SetSidebarWidth(SidebarWidth)
		if s.setup != nil {
			s.setup(r)
		}
		// The face the page is set in. The default is Inter, the sans; the
		// "-newsreader" shots set the serif so the two can be compared.
		pageFamilyName = familyInter
		if strings.HasSuffix(s.name, "-newsreader") {
			pageFamilyName = familyNewsreader
		}
		tt := ui.NewTester(r.FrameView, s.width, s.height)
		tt.SetDark(s.dark)
		if s.scale != 0 {
			tt.SetScale(s.scale)
		}
		tt.Frame()
		tt.Frame()
		// Settle before capturing. The tester's clock stands still, so an
		// animation that outlives two frames is captured half-done: the dark
		// shots held the window mid-crossfade, its paper still light under
		// dark chrome, because the paper's 180 ms fade had not been given the
		// time to finish. A second covers every animation the window runs —
		// the paper fade, the reveal's 300 ms, the panels' spring.
		tt.Advance(time.Second)
		tt.Frame()
		// The chrome's face is what ShellTheme reads, and the shots must show the
		// window the reader gets: resetting it to "" would photograph a
		// system-font chrome the app no longer draws.
		pageFamilyName = familyInter
		f, err := os.Create(filepath.Join(dir, s.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}
