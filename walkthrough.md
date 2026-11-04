# walkthrough.md — muo follows "calm reader" design

Result: the app now matches the design HTML in both appearances. Verified by
running the app and capturing dark and light screenshots.

## Changes by design section

1. Palette (`muo/theme.go`) — all tokens from the HTML `:root`: page `#fbfaf7`
   / `#1d1b18`, chrome `#f3f0e9` / `#25221e`, ink `#2b2824` / `#e7e2d8`, muted
   `#6b645a` / `#a8a094`, lines `#e6e1d6` / `#34302a`, rust accent `#b4532a` /
   `#e08a5c` (was ink blue). Updated `muo/palette_test.go` expected values.
2. Reading surface (`muo/mdtheme.go`) — code blocks use the design's flat code
   tone `#f1ede4` / `#292621` instead of a computed mix.
3. Fonts (`muo/fonts_page.go`, `muo/theme.go`) — page set in
   "Charter, Iowan Old Style, Georgia" (MyGo resolves the first available);
   chrome set to monospace, per the design's `.ui` class. Newsreader and Inter
   stay bundled as alternates.
4. Header (`muo/header.go`) — no code change needed; it inherits the monospace
   theme. The document name was already monospace.
5. Details (`muo/pill.go`, `muo/panels.go`) — progress bar fill is now the
   accent at 70%, per the design's `.bar i`. The active file row carries the
   design's inset accent bar (2px start-edge border). Line-height already
   matched the design's 1.8 at reading sizes.

## Verification

- `go build ./...` and `go test ./muo/... -count=1` pass.
- Ran the app on `sample.md`, captured dark and light window shots; both match
  the design's tokens (colors, serif page, monospace chrome, rust accent).
