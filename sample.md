# The lighthouse at Lindesnes

My grandmother kept a postcard of the Lindesnes lighthouse pinned above her
kitchen telephone: a white tower on a black rock at the very bottom of Norway,
where two seas meet and the weather arrives from both at once. She had never
been there. The postcard came with a letter from a cousin who had, and the
letter said only that the keeper had made them coffee and that the fog came in
so fast the coffee went cold before the view did.

## What a light actually does

A lighthouse does not warn ships away from the shore. That is the common
mistake, and it gets the whole institution backwards. A light tells a navigator
where they are: count the flashes, time the interval, measure the colour, and
the pattern matches exactly one light in the catalogue, and so places you on
the sea to within a mile or two. The characteristic of Lindesnes is written in
the light list as *Fl(2) 20s* — two flashes, silence, two flashes again, then
twenty seconds from the start of one pattern to the start of the next.

That is the whole grammar. From it, a keeper's whole craft followed:

| Signal | Meaning | Why it works |
| ------ | ------- | ------------ |
| Fl(2) 20s | Identity | No other light repeats the pattern |
| Red sector | Danger | Colour read at a glance, without counting |
| Fog signal | Backup | When the light itself is swallowed |

The red sector is the part sailors remember. Around the shoal east of the
tower the beam is filtered red, so a navigator who sees red knows not only
where the light is but what lies between them and it — without counting, in
the one second they have to look up from the compass.

## Keeping it lit

The keeper's log from 1946 records a November of small failures. The wick had
to be trimmed every four hours; the clockwork that turned the lens ran down
like any clock; and in the worst weather the lantern glass iced on the outside
from the spray and on the inside from the breath of the lamp itself. The
machine was simple and the work was endless, which is the bargain every
reliable thing makes.

> Automation reached Lindesnes in 1987. The last keeper left the light working,
> swept the stairs, and wrote in the log that the lamp "would not miss him."
> It has not missed a night since.

```go
// Schedule returns the light's characteristic: two flashes in each
// twenty-second period, as the light list prints it.
func Schedule() []Phase {
	return []Phase{
		{On: true, For: 2 * time.Second},
		{On: false, For: 2 * time.Second},
		{On: true, For: 2 * time.Second},
		{On: false, For: 14 * time.Second},
	}
}
```

## Why the postcard stayed

The cousin's letter is long gone, and the kitchen telephone with it. What
stayed is the idea the postcard carries: that somewhere at the edge of the map
a small machine does one thing, every night, without an audience. Most of what
we build wants to be looked at. The light only wants to be seen by whoever
needs it, and it does not care whether anyone is watching it work.

---

*This document is also the reader's sample file. It exercises the blocks a
reader meets — headings, a table, code, a quotation — so the type can be judged
on all of them. The column is held at 72 characters, and the type size follows
your display and how far you sit from it; both are set in Reading Settings.*
