package muo

import (
	"image"

	"github.com/egoist/mygo/ui"

	"example.com/muo/muo/pdf"
)

// The page raster. MyGo's bitmap is what the view draws; the pixels come from
// the PDF interpreter on a goroutine, so a heavy page never freezes the window.

// pdfPageRaster is one page of the file being read: its size in points, the
// bitmap it currently holds, and the density that bitmap was drawn at.
type pdfPageRaster struct {
	page    int
	w, h    float32 // points
	width   int     // pixels
	height  int
	bitmap  *ui.Bitmap
	err     string
	loading bool
}

// beginPage starts a render when the page on screen needs one at the density
// the window is drawn at.
func (r *Reader) beginPage(c *ui.Context, target float32) {
	if r.file == nil || !r.file.HasPage(r.viewing) {
		return
	}
	pw, ph := r.file.PageSize(r.viewing)
	if pw <= 0 || ph <= 0 {
		return
	}
	// The page is drawn at the pixel density the window is rendered at, so a
	// 2× laptop panel gets twice the pixels of the same window on a 1× screen:
	// the text stays sharp instead of being upscaled.
	scale := float32(r.typ.EffectivePPI / 72)
	if scale < 1 {
		scale = 1
	}
	if scale > 3 {
		scale = 3
	}
	width := int(target * scale)
	if width < 200 {
		width = 200
	}
	if width > 4000 {
		width = 4000
	}
	if r.raster != nil && r.raster.page == r.viewing {
		if r.raster.loading || r.raster.width >= width-16 || r.raster.err != "" {
			return
		}
	}
	if r.raster != nil && r.raster.loading && r.raster.page == r.viewing {
		return
	}

	page, want, path := r.viewing, width, r.doc.Path
	r.raster = &pdfPageRaster{page: page, w: float32(pw), h: float32(ph), loading: true}
	win := r.window
	if win == nil {
		return
	}
	go func() {
		doc, ok := pdf.Load(path)
		if !ok {
			win.Update(func() {
				if r.raster != nil && r.raster.page == page {
					r.raster.loading = false
					r.raster.err = "This file could not be read."
				}
			})
			return
		}
		img, err := doc.RenderPage(page, want)
		win.Update(func() {
			if r.raster == nil || r.raster.page != page {
				return
			}
			r.raster.loading = false
			if err != nil {
				r.raster.err = err.Error()
				return
			}
			r.raster.bitmap = ui.NewBitmap(img)
			r.raster.width, r.raster.height = img.Bounds().Dx(), img.Bounds().Dy()
		})
	}()
}

// pageView draws the page's pixels, a quiet indeterminate mark while they
// arrive, or the reason they could not be drawn with a way back.
//
// The placeholder is grey paper with a spinner, not a skeleton of the page:
// a fake page that then becomes the real one is a promise about the layout
// the raster cannot keep, and the spinner makes no promise at all.
func (r *Reader) pageView(c *ui.Context, target float32, pal pagePalette) {
	t := c.Theme()
	p := r.raster
	if p == nil || p.page != r.viewing {
		r.pagePlaceholder(c, target)
		return
	}
	switch {
	case p.err != "":
		ui.Column(c).FillWidth().Height(target*1.414).
			Background(t.SurfaceHover).Radius(2).
			AlignItems(ui.Center).Justify(ui.Center).Gap(t.Space(3)).
			Padding(t.Space(6)).Children(func() {
			ui.Text(c, "This page could not be drawn: "+p.err).
				TextColor(t.Danger).MaxWidth(420).
				TextAlign(ui.Center).LineHeight(1.5)
			if ui.Button(c, "Try Again").Clicked() {
				r.goToPage(r.viewing)
			}
		})
	case p.bitmap != nil:
		ui.Box(c).FillWidth().Radius(2).
			Shadow(0, 2, 18, 0, ui.RGBA(0, 0, 0, 0.16)).Children(func() {
			ui.Image(c, p.bitmap).FillWidth().
				// The page arrives as a whole picture, so its content
				// transition is one fade: the old page gives way to the new
				// rather than the two sitting side by side. Numeric is off,
				// and the animation is the window's own brief ease.
				ContentTransition(ui.ContentTransition{
					Animation: &ui.Animation{Duration: 180 * animationUnit, Ease: ui.EaseOut},
				})
		})
	default:
		r.pagePlaceholder(c, target)
	}
}

// pagePlaceholder is the room the page will take, with the mark that says
// the window is working on it rather than having lost it.
func (r *Reader) pagePlaceholder(c *ui.Context, target float32) {
	t := c.Theme()
	ui.Box(c).FillWidth().Height(target*1.414).
		Background(ui.RGBA(0, 0, 0, 0.05)).Radius(2).Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).
				Label("Rendering page").Children(func() {
				ui.Spinner(c)
				ui.Text(c, "Rendering…").FontSize(typeCallout).
					TextColor(t.TextMuted).SingleLine()
			})
		})
	})
}

// unusedImage keeps the image import honest while the bitmap path is what the
// view draws.
var _ image.Image
