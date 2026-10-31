package muo

import (
	"github.com/egoist/mygo/ui"
)

// The shortcuts sheet. The footer promises "Press ? for shortcuts", and a
// promise the window does not keep is worse than one it never made, so ?
// opens this: every command the window answers, one list, over the page.
//
// It is an overlay rather than an alert: nothing is being asked, so nothing
// should be demanded back. Escape closes it, as Escape closes every other
// mode in this window, and so does pressing ? again.

// shortcutsOverlay draws the sheet while r.shortcutsOpen. It is built inside
// ui.Overlay from the frame, so it sits over everything and takes nothing
// from the layout beneath it.
func (r *Reader) shortcutsOverlay(c *ui.Context) {
	t := c.Theme()
	w, h := c.Size()

	// The scrim quiets the page behind the list without hiding it: the sheet
	// answers a question about the window, and the window should stay visible
	// under the answer.
	ui.Box(c).Absolute().Top(0).Left(0).Width(float32(w)).Height(float32(h)).
		Background(t.Text.Alpha(0.18)).PassThrough().Children(func() {
		if c.Shortcut(0, ui.KeyEscape) {
			r.shortcutsOpen = false
		}
	})

	ui.Row(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		AlignItems(ui.Center).Justify(ui.Center).PassThrough().Children(func() {
		sheet := ui.Column(c).Width(420).MaxWidthPercent(92).
			Padding(t.Space(5), t.Space(6)).
			Radius(14).Gap(t.Space(3)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 8, 32, 0, palette(appearanceDark(c)).shadow.Alpha(0.25)).
			Label("Keyboard Shortcuts")
		// The same fade the settings pane takes: brief, eased out, and gone
		// as quickly as it came. A list of keys that flies in would be motion
		// about motion.
		sheet.Transition(ui.ElementTransition{
			Enter:    &ui.Motion{Opacity: 0, Y: 6},
			Duration: 150 * animationUnit,
			Ease:     ui.EaseOut,
		})
		sheet.Children(func() {
			ui.Text(c, "Shortcuts").FontSize(typeTitle3).FontWeight(600).
				TextColor(t.Text)
			r.shortcutRow(c, "⌘O", "Open a file")
			r.shortcutRow(c, "⌘F", "Find in the document")
			r.shortcutRow(c, "⌘,", "Reading settings")
			r.shortcutRow(c, "⌘B", "Show or hide the files pane")
			r.shortcutRow(c, "⌘+ / ⌘−", "Larger or smaller type")
			r.shortcutRow(c, "⌘0", "Follow the type model again")
			r.shortcutRow(c, "Alt+↑ / Alt+↓", "Previous or next PDF page")
			r.shortcutRow(c, "Zen", "Zen mode; Escape leaves it")
			r.shortcutRow(c, "Esc", "Leave the mode you are in")

			ui.Box(c).FillWidth().Height(1).
				Background(t.Border.Alpha(0.7)).Margin(t.Space(1), 0)

			ui.Text(c, "The column is 72 characters. The type size follows your display and how far you sit from it.").
				FontSize(typeCallout).LineHeight(1.5).
				TextColor(t.TextMuted)
		})
	})
}

// shortcutRow is one command: the keys in a keycap on the left, what they do
// on the right, so a scan down the left edge reads every chord at once.
func (r *Reader) shortcutRow(c *ui.Context, keys, what string) {
	t := c.Theme()
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(t.Space(2)).Children(func() {
		ui.Row(c).Width(110).Shrink(0).Children(func() {
			ui.Text(c, keys).Font("monospace").FontSize(typeCallout).
				TextColor(t.Text).SingleLine()
		})
		ui.Text(c, what).FontSize(typeCallout).
			TextColor(t.TextMuted).Grow(1)
	})
}
