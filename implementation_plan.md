# implementation_plan.md — muo follows "calm reader" design

Source: `muo – calm reader.html`. The design breaks into 5 sections.
Each is done one at a time, tests run after each.

## Design tokens (from the HTML `:root`)

| token | light | dark |
|---|---|---|
| bg (page) | `#fbfaf7` | `#1d1b18` |
| panel (chrome) | `#f3f0e9` | `#25221e` |
| text | `#2b2824` | `#e7e2d8` |
| text2 (muted) | `#6b645a` | `#a8a094` |
| faint | `#9a9387` | `#7d766b` |
| line | `#e6e1d6` | `#34302a` |
| accent | `#b4532a` | `#e08a5c` |
| code bg | `#f1ede4` | `#292621` |

Fonts: page = Charter → Iowan Old Style → Georgia (serif chain). Chrome = monospace 12px class (`ui`).

## Section 1 — Palette (color)
Files: `muo/theme.go` (palette func).
- light: paper `#fbfaf7`, chrome `#f3f0e9`, raised `#ebe6db`, pressed `#e2dccf`, border `#e6e1d6`, ink `#2b2824`, body `#2b2824` (design has one text), muted `#6b645a`, accent `#b4532a`, accentInk `#fff`, accentFill `#b4532a`.
- dark: paper `#1d1b18`, chrome `#25221e`, raised `#2e2a25`, pressed `#37322c`, border `#34302a`, ink `#e7e2d8`, body `#e7e2d8`, muted `#a8a094`, accent `#e08a5c`, accentInk `#1d1b18`, accentFill `#e08a5c`.
- keep good/near/bad semantic colors (comfort gauge), keep shadow.
- Check 4.5:1 for muted on paper/chrome; note exceptions in comments if any.

## Section 2 — Reading surface (page colors)
Files: `muo/app.go` (readingSurface), `muo/palette.go` (pageColors unchanged logic).
- readingSurface already derives from palette(); verify bg/fg/muted/rule/selection match tokens (selection = accent).
- `muo/mdtheme.go`: code block background becomes the flat design token (`#f1ede4` / `#292621`) instead of the ink mix; keep token colors checked against it.

## Section 3 — Fonts
Files: `muo/fonts_page.go`, `muo/theme.go`.
- Page family: `pageFamilyName` → a family list "Charter, Iowan Old Style, Georgia". Verify `ui.ShapeText`/Measure resolves the list (typography.go Advance passes family straight through — confirm ShapeText accepts comma lists; if not, resolve the first available family once at init and use that single name).
- Chrome: `chromeFamily = "monospace"` (theme.go ShellTheme already sets `t.Font` when non-empty).
- Keep Newsreader + Inter bundled (fonts page setting still offers them; confirm fonts_page UI still lists three choices).
- readingLineHeight: design line-height 1.8 → keep the existing serif branch (1.72–1.84), no change needed unless measurements disagree.

## Section 4 — Header (monospace chrome, quiet bar)
Files: `muo/header.go`.
- Header inherits theme font → becomes monospace automatically via Section 3.
- Sizes: design uses 12px chrome. Check header text sizes (typeCallout 12 already; typeSubhead 11 for meta). Minimal code change expected.
- Document name already monospace (`Font("monospace")` — consistent).

## Section 5 — Panes, pill, progress bar (accent details)
Files: `muo/pill.go`, `muo/panes.go`, `muo/reader.go`.
- Progress bar fill: `t.TextMuted.Alpha(0.5)` → accent (`p.accent` at ~0.7 opacity, per design `.bar i { background: var(--accent); opacity: .7 }`).
- Pill: chrome surface + border already match design (`.status` = panel bg, line border). Monospace via theme. No structural change.
- Panes (files/outline): selected row already has inset accent bar (design `box-shadow: inset 2px 0 var(--accent)`) — verify panes.go uses accent for the chosen row; change if not.
- Code block header/labels: already muted chrome text; colors follow Section 1.

## Order & verification
1 → 2 → 3 → 4 → 5. After each: `go test ./muo/...`.
Palette tests (`palette_test.go`, `typography_test.go` TestReadingSurface values) may assert old hexes — update expected values to the new tokens.
Finally: build `go build`, run `tools/shot.ps1` for light+dark reading shots, compare against the design HTML side by side.
