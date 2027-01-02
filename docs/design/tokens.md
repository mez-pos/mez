# Design tokens

The second mez design language (ADR-425, decided 2026-11-03). This file is
the source of truth. If a colour, size or width is needed and is not here,
add it here first, then use it. Never introduce a colour outside this
sheet. The plan, the research and the critique behind it are in
`redesign-2026-11-03.md`; the first two languages are kept as history in
`tokens-mez-2026-10.md` (ADR-128) and `tokens-nofiltr.md`.

**Built in Phase 19.** `tokens.css`, the preset and the fonts carry these
values since Task 2a, the primitives since Task 2b, and every screen is
redrawn in them. A fix uses roles (classes) only, never a hex. In Task 23c
this sheet was read against the build and, where the two disagreed, one
of them was corrected (ADR-530). `DESIGN.md`, impeccable's record written
from the build, stays on the maintainer's machine (ADR-381): this sheet is
the repository's record.

## The language in one paragraph

An instrument, not a menu. Ink on a warm neutral. One face, Geist, with
tabular figures everywhere. Ink commits: it is the one action colour, and
a screen has one primary. Mustard asks for attention. Green, red and blue
only describe a state, and always beside a word. Tiles carry a name and a
price. Corners are 12px, buttons 10px, nothing is a pill but an avatar or
a dot. No decoration on a working screen. The kitchen wears the same
language on night: light on dark, the state in a band.

## Colour, in four rules

1. **Ink commits.** The primary action (Pay, Send on a screen whose job is
   sending, Save, Confirm) is an ink fill. One per screen. Nothing else is
   filled with ink except the chosen item in a list or a segmented control,
   a count badge (a tile's quantity, the open orders' count) and the toast
   that says a thing is done: none of them is an action.
2. **Mustard asks.** A guest request, Waiting, the unsent count on Send. On
   the kitchen it is Waiting, CHANGED and what asks to be pressed (Undo, the
   pager when it counts what is new, "goes on"), and nothing else: New, a
   note and a count of two or more are neutral (ADR-767). A button is mustard only while it asks to be pressed again or looked at
   (the kitchen's armed "Tap again to change station", a change not yet
   seen, CHANGED), with ink text, on either surface. Never a commit's fill,
   never body text on a light ground.
3. **Green, red and blue describe a state, always beside a word.** Green is
   money in and good to go (Paid, Ready, Free, Online), and the change to
   hand back beside the word Change (`terminal-tender.md`). Red is Late, a
   voided line on the kitchen, failed and destructive; a voided record
   anywhere else (a payment, a bill's line, a bill on the day's list) is
   neutral and struck through, since it stays in view for good
   (`02-domain.md`). Blue is Seated, Preparing, Held and plain
   information. On a kitchen card a dish's quantity takes its stage's ink,
   beside the stage's word in the band. A dot or a fill without its word
   is a bug.
4. **Nothing else is coloured.** No brand colour on chrome, no tinted
   headers, no coloured icons. The mark's mustard and green live in the
   logo.

Why ink and not green for Pay: green is Paid, Ready and Free on the same
screens as the Pay button, and a till full of green chips hides a green
primary. Ink is the one colour nothing else uses.

## Surfaces

Two surfaces, as before. `data-surface="paper"` is every screen but one.
`data-surface="ink"` is **night**, the kitchen display's ground, and the
till's when a device turns it on ("Text size and night" in the profile's
menu, Task 22a, ADR-499).

| Role | Paper | Night | Use |
|---|---|---|---|
| `canvas` | `#F6F4EF` | `#1B1916` | The page ground. Warm, not cream |
| `chrome` | `#FFFFFF` | `#221F1C` | Header, sidebar, rail |
| `raised` | `#FFFFFF` | `#2A2622` | Cards, tiles, the ticket, sheets |
| `raised-high` | `#FAF8F4` | `#34302B` | A pressed or hovered card |
| `sunken` | `#F0EDE7` | `#151311` | Keys, wells, segmented controls, a stepper's track |
| `selected` | `#EEEAE3` | `#3A352F` | A selected row that is not the screen's choice in ink |

## Text

| Role | Paper | Night | Use and contrast |
|---|---|---|---|
| `fg` | `#1B1916` | `#F4F1EA` | Text and titles. 16.0:1 on canvas; 13.3:1 on the night ticket |
| `fg-2` | `#5C564E` | `#D2CBC0` | Secondary text, modifiers. 6:1 or more on every paper ground |
| `fg-3` | `#6F685E` | `#ABA397` | Quiet text, meta. 4.5:1 or more on every ground and tint in this sheet |

`fg-muted`, `fg-faint` and `fg-heading` were separate inks; they become
names for `fg-3`, `fg-3` and `fg`. Titles are not a colour: they are `fg`
at a weight.

## Lines

| Role | Paper | Night | Use |
|---|---|---|---|
| `line` | `#E6E1D8` | `#3A3530` | Card edges, dividers, the hairline under a header |
| `line-soft` | `#EEEAE3` | `#302C28` | Row dividers inside a table |
| `line-strong` | `#D3CCC0` | `#4D4740` | Secondary buttons, a stepper's frame |
| `line-field` | `#8F877A` | `#857D72` | A field's edge: every input and select. 3:1 on its white fill, the page and the well (3.55, 3.23 and 3.04 on paper; 3.7 and 3.23 on the ticket and its hover at night), since a white field on a white card is found by its edge alone (WCAG 1.4.11; TECH-33, ADR-528) |

## Action

| Role | Paper | Night | Use |
|---|---|---|---|
| `accent` | `#1B1916` | `#F4F1EA` | The primary's fill; the chosen category, nav segment or tab |
| `accent-hover` | `#3A352F` | `#FFFFFF` | Hover and pressed |
| `accent-fg` | `#FFFFFF` | `#1B1916` | Text on the fill. 17.5:1 on paper, 15.6:1 on night |
| `accent-text` | `#1B1916` | `#F4F1EA` | A text button or link: ink, underlined on hover |

On night the primary is light on dark. The kitchen's one button per card
(Start, then Ready) is that primary only on the ticket picked by the keys;
on every other it is a quiet bar (`selected`, a `line-strong` hairline over
it, its word in `fg`), since thirteen primaries were the brightest things
on the board (ADR-752, 6). The Ready of a ticket a cook has begun is the
info chip's pair, `chip-info-fg` on `chip-info-bg`, whatever its band says,
with no hover of its own (ADR-767, ADR-768). For 8 seconds after its tap
failed it is the danger chip's pair, with a warning sign (ADR-764). Failed
is drawn before picked, and picked before begun. K1's mustard Start and green Ready are not
taken.

## Attention

| Role | Paper | Night | Use |
|---|---|---|---|
| `highlight` | `#E7A83A` | `#E7A83A` | The mark's top; the unsent count; the kitchen's New rule |
| `highlight-fg` | `#1B1916` | `#1B1916` | Text on a solid mustard fill. 8.4:1 |
| `highlight-text` | `#6B4800` | `#EDB54F` | Mustard as text: "Not sent", Waiting. 7.5:1 on canvas, 8.1:1 on the night ticket |
| `highlight-tint` | `#FBF0D9` | `#3D3018` | The guest-request pill, a Waiting band, a note's box |

**Never white on mustard** (2.1:1). The plan's `#6B4800` as text on the
solid mustard fill is 3.9:1 and fails; on the solid fill the text is ink.

`attention` (terracotta) and its five shades retire. Its uses were the
active navigation item (now `accent`), New order and Export (now the
screen's primary, or a secondary button when the screen has one already).

## Status

Each state is a word, an ink, a tint, and on night a rule. The ink holds
4.5:1 on its tint, on `raised` and on `canvas`; on night the light text
holds 7:1 or more on every band.

| Tone | Words | Paper ink, tint | Night ink, band, rule |
|---|---|---|---|
| `success` | Paid, Ready, Free, Online, Served, Closed (an order settled), Printed | `#1F6B3A`, `#E5F2E7` | `#8FD3A3`, `#1C3A27`, `#3FA163` |
| `danger` | Late, Void (the kitchen's), Failed, Refunded, Remove, an allergy or a removal | `#A63A26`, `#FBE9E5` | `#FF9C87`, `#4A1F19`, `#E0533D` |
| `info` | Seated, Preparing, Held, plain information | `#2D5A9E`, `#E7EEF9` | `#9DBBEF`, `#1E2C45`, `#5B8DEF` |
| `warning` | Waiting, New (kitchen), Not sent, Paying, a guest request | `#6B4800`, `#FBF0D9` | `#EDB54F`, `#3D3018`, `#E7A83A` |
| `neutral` | To clear, Closed (a venue on mez Cloud), Off, Draft, Void and Voided on a record (struck through) | `#5C564E`, `#EDE9E2` | `#D2CBC0`, `#34302B`, `#4D4740` |

In code each tone is `status-<tone>` (the ink), `chip-<tone>-bg`,
`-border` and `-fg` (a chip), and `rule-<tone>` (an outlined chip's line, a
card's edge, a bar: the paper ink on paper, mustard for `warning`, the night rule
on night).

The old `accent` chip tone (Late in terracotta) retires: Late is
`danger`, and the tone is gone from the code since Task 23c. The old
Reserved purple retires; nothing used it.

The destructive button is `danger` ink on its tint, hover `#F7DDD6`, edge
`#EBC9C0`, and is always confirmed. A solid red fill is for two things: the
last step of a destructive confirmation, and an allergy on the kitchen's
tickets, the one mark on the board that can harm a guest (Phase 20 Task
23a, ADR-581) (`danger-fill`, `#A63A26`, with `danger-fg` white text,
6.5:1, on both surfaces: `accent-fg` is ink at night and must never sit on
red).

**Tables' six states** (Task 11) each take a fill and a word, so the floor
reads from across the room: Free `success` tint, Seated `info` tint,
Ordered an ink outline with an ink head band, Paying `warning` tint, To
clear `neutral` tint, Paid a solid green fill with white text. Ordered is
never a solid black tile: from a distance it reads as closed. Paid is never
the same green as Free (TBS-24). Built in Task 11a (ADR-440): the chips
follow the tiles. Ordered's chip is the `ink` tone, an ink outline and ink
text on `raised` (ink fills only what is chosen); a table paid in full is
`success` drawn solid (`solid` on the chip's spec), `bg-success` with
`success-fg`, the text on the solid green: white on paper, ink at night,
where the green is light. Late on a tile is a red chip, "Late", beside its
name; a guest's phone asking to order is the mustard "Wants to order".

**A kitchen card** (Tasks 12 and 13a, ADR-444; redrawn in Phase 21 Task
19, ADR-752 and ADR-755), on night and on paper: a head band that says one
word on that word's ground, then the dishes, then a bar. Every size on it is
the display's own (below); nothing on it is at a size of the page's scale.

| Word | Band | Its chip | Timer | The card's edge |
|---|---|---|---|---|
| New | `raised`, the card's own | outlined in `line-strong`, its word `fg-2`; solid in its first minute, `canvas` on `fg` (KDS-1, ADR-768) | `fg` | `line` |
| Preparing | `info` | outlined in `rule-info` | `fg` | `rule-info` at 30% |
| Waiting | `warning` | outlined in `rule-warning` | `highlight-text` | `rule-warning` at 30% |
| Late | `danger` | outlined in `rule-danger` | filled: `canvas` on `danger` | 3px `rule-danger` |
| All up (the expo's) | `success` | solid `success` | as its time | `rule-success` at 30% |

The line under a band is its edge's colour, at 30% for Late too. An
outlined chip stands on `raised` whatever its band: a tint on its own tint
would vanish. It draws its line inside its box (`inset-ring`), so the chip
row is one height whatever it holds (ADR-585). **Late alone is filled**, so
it is told from Waiting without its colour; on paper its timer is the same
red as an allergy's, which has its warning sign: in words under its dish,
the sign alone beside the ticket's name (ADR-765).
Late's other 2px are a ring laid over the card inside its own 1px edge,
never a wider border: the words inside keep their width. A note's box is
`selected` with its words in `fg` and an edge in `line-strong`. After the chips the
source takes the room they leave and is cut short, never a second line but
where three chips leave it none.
**Packed to go is a bag**, outlined in `line-field`, its glyph `fg`: beside
the name and the size of an allergy's sign, or after the chips and as tall as
they are when that sign is there (ADR-770).
Every chip and box inside a card is at `rounded-ticket`.

The card pads `--ticket-pad` at its sides and nothing at its foot, but for
one longer than a column, each part of which keeps a 32px strip at its foot
for the word that it goes on, as each after the first keeps 40px at its top
for "T6 · continued" (ADR-761): bold at `text-ticket-sub`, `highlight` with
`highlight-fg` where the page cuts it, `fg-2` on the card where it goes on
beside. Its
band `--ticket-row-pad` over and under its two rows. Its rows are parted by
`line`, not `line-soft`. A dish's box is edged in `line-field`, as a field
is, 3:1. **How many is at the row's left, bold at the dish's size**: "1×"
in `fg-2` and two or more in `fg` (ADR-767), dimmed with the name once all
are made. Such a row's box holds how many are made, in `fg`
inside a `rule-success` edge, then the tick on the `success` tint; ten or
more have a box 8px wider from the start. The minus under the quantity is
a key edged in `line-field`, 4px shorter than the box, in room the row has
from the start; what takes its tap is the row's left end over its whole
height (41, 44 and 60px wide). Its button is a bar from edge to edge, `--ticket-act` tall,
`--ticket-gap` under the dishes, and its focus is drawn 4px inside it, since
the card's edge cuts what is outside. A key's cap is solid `fg` with its
digit in `canvas` at `text-ticket-dish`, before the name and shorter than
it; on a display with keys every card keeps the cap's room whether or not
it shows one, so that no card is taller for being on the page in view
(ADR-755). A ticket picked by the keys takes its edge in `fg`, a 3px `fg`
ring inside it and the primary on its button, all of it outside the band's
words: a ring set 4px in crossed the name's and the timer's tops (EK-9,
ADR-595); the band, its word and the timer say the tone while it is picked.
A change not yet seen takes a 2px mustard ring inside the edge, lighter than
Late's 3px (ADR-767); on a Late card it is 2px in, inside the red, and on a
picked card 3px in, inside the pick's, so the two show at once. On
a station's board, a ticket that lands, as it comes and once, takes a 4px
mustard ring, held for a second and a half and faded out by the third
(`animate-land`, opacity alone, so it shows where motion is reduced;
nothing moves, since the board measures where its cards are) (EK-8,
ADR-594). Every ring is cloned with the card where it goes on into the next
column. The pass names a ready ticket at `text-xl` in the dock (ADR-757),
and at `text-lg` over its minutes when it is full (ADR-767). The minutes are
`success`, `highlight-text` from 5, and from 10 `canvas` on filled `danger`,
as a Late card's timer is.

**A kitchen card's three sizes** (ADR-752, Phase 21 Task 18). The display
chooses one for how far off it is read, and the whole card moves with it:
Regular to start, Compact for a tablet at the station, Far for a screen
across the kitchen. The values are px, fixed for each size: neither a
share of the screen nor scaled by the device's text size. They are tokens
in a sheet of their own, `web/shared/ticket-sizes.css`, which the terminal
alone imports (the guest's 60 KB would carry them for nothing, ADR-754):
Regular on the root, the others on `data-ticket-size`, a word on the
board's `main`. **Nothing on a card takes a size from the page's scale**
(`card-styles.test.ts`).

| Token | Class | Compact | Regular | Far | For |
|---|---|---|---|---|---|
| `--ticket-name` | `text-ticket-name` | 22 | 28 | 36 | The ticket's name, 700 |
| `--ticket-timer` | `text-ticket-timer` | 17 | 20 | 26 | Its timer, 700 |
| `--ticket-dish` | `text-ticket-dish` | 15 | 17 | 22 | A dish, 600; a count; a key's digit; a station on the expo's card |
| `--ticket-sub` | `text-ticket-sub` | 13 | 14 | 16 | Choices, a removal, a note, the allergy's box |
| `--ticket-state` | `text-ticket-state` | 12 | 14 | 18 | The chips' words, in a line of the source row's, so a chip is no taller (ADR-770) |
| `--ticket-meta` | `text-ticket-meta` | 12 | 12 | 14 | The source row, and VOID with its reason |
| `--ticket-act-text` | `text-ticket-act` | 15 | 15 | 18 | The button's word |
| `--ticket-row` | `min-h-ticket-row` | 40 | 48 | 52 | A dish's row, at least |
| `--ticket-act` | `min-h-ticket-act` | 44 | 48 | 52 | The button |
| `--ticket-box` | `size-ticket-box` | 20 | 22 | 26 | A dish's box: its tick, or how many are made |
| `--ticket-qty` | `min-w-ticket-qty` | 22 | 24 | 36 | How many, in a gutter at the left of every row; the minus under it |
| `--ticket-pad` | `px-ticket-pad` | 7 | 8 | 12 | The card's sides |
| `--ticket-row-pad` | `py-ticket-row-pad` | 5 | 5 | 8 | Over and under a dish, and the head band |
| `--ticket-gap` | `mt-ticket-gap` | 6 | 8 | 8 | From the last dish to the button |
| `--ticket-radius` | `rounded-ticket` | 5 | 5 | 6 | Its chips, its boxes, Late's timer, a key's cap: 8px on a 17px chip is a pill |
| `--ticket` | `min-w-ticket` | 190 | 236 | 300 | A column's floor |

A glyph on a card is sized in em by the word it stands with. The floors
hold at every size (a tapped label 15px, a sentence 13, capitals 12), and
on Regular and Far what is tapped is 48px or more; Compact is dense on
purpose. Within a size the chrome gives before the type does.

## Charts

A chart's series take `series-1` to `series-6`, in order, so a sales chart
never borrows a state's colour: Dine-in is not "Ready" because it is green.

| Role | Paper | Night |
|---|---|---|
| `series-1` | ink `#1B1916` | `#F4F1EA` |
| `series-2` | mustard `#E7A83A` | `#E7A83A` |
| `series-3` | `#6F685E` | `#ABA397` |
| `series-4` | `#D3CCC0` | `#4D4740` |
| `series-5` | `#6B4800` | `#EDB54F` |
| `series-6` | `#E6E1D8` | `#3A3530` |

They differ in lightness as well as hue, and each sits at 1.5:1 or more
from its neighbours (the last beside the first, as in a ring), so the
slices part for a reader without colour vision. Every series has a word
beside it in a legend; a colour alone never names one. More than six is
"Others".

## Focus and selection

One rule (ADR-403): a 2px ring, 2px outside the edge, in `info` blue
`#2D5A9E` on paper (6.2:1 on canvas) and mustard `#E7A83A` on night (7.2:1
on the ticket). Fields and buttons take the same ring. In code it is
`focusButton` and `focusField` from `web/shared/ui/focus.ts`, never written
out.

A chosen thing is never drawn as focus. A chosen item in a list or a
segmented control is filled with `accent`; a chosen option in a group
(an item's choice, a table on the plan) takes `selectedRing`, a 2px `fg`
ring inside its edge. The kitchen's ticket picked by the keys is the same
kind of ring at 4px, read from two metres (`TicketCard.tsx`).

## Typography

### Faces

| Face | Class | For |
|---|---|---|
| **Geist** (variable, SIL OFL) | `font-sans` | Everything on screen |
| **Geist Mono** | `font-receipt` | The receipt and KOT previews, nothing else |
| Noto Sans Devanagari, Kannada, Tamil, Telugu, Malayalam | in the `font-sans` stack | A venue's language, loaded by `unicode-range` only when its text appears |
| Fraunces 600 | none | The logo lockup only, as drawn in `web/shared/brand/` |

Archivo, Caveat and DM Sans leave the apps. **Tabular figures everywhere**:
`font-variant-numeric: tabular-nums` on every app's root, so a column of
rupees aligns with no special class. Geist has the feature; Archivo was
only ever a workaround for DM Sans lacking it (ADR-128). Inter is the
one-line fallback if the venue PC renders Geist badly at 13px (ADR-425).

The guest app loads Geist alone, one variable file, inside its 72 KB font
budget (ADR-397); Geist Mono and the Indic faces are never in its bundle
unless the venue's language needs one.

### Scale

A fixed scale, ratio about 1.2. Each size is its px times `--text-scale`,
the device's text size (below); the px are at Regular. The root's font
size is never changed: rem stays 16px, so Tailwind's spacing does not move
with the text (`tokens.css`). A class sets the size only (`text-meta` its
tracking too); the weight and the capitals are the call site's, as the
table has them, and text given none is Geist 400.

| Class | Size | Weight | Role |
|---|---|---|---|
| `text-meta` | 12px | 600, uppercase, `.06em` | Section labels, chip words. Never tapped |
| `text-sm` | 13px | 400 | Secondary text, table cells, a line's modifiers in the rail |
| `text-base` | 15px | 400, 600 for a label | Body; every tappable label |
| `text-lg` | 17px | 600 | Emphasised rows, dish names in the rail |
| `text-xl` | 20px | 650 | Section titles |
| `text-title` | 24px | 650 | Page titles, the table's name in the rail |
| `text-total` | `clamp(28px, 1rem + 1.6vmin, 32px)` | 700 | The one total on a screen |
| `text-number` | `clamp(28px, 1rem + 1.6vmin, 32px)` | 700 | The daily number where it names a ticket on paper: the rail's head, the paid panel |
| `text-kitchen` | `clamp(24px, 0.5rem + 2vmin, 30px)` | 600 | What the kitchen's choice of station says while it loads. Not a ticket's: that has sizes of its own ("A kitchen card's three sizes", ADR-752) |
| `text-display` | `clamp(40px, 1rem + 3vmin, 48px)` | 700 | A pickup or pairing code; the kitchen's choice of station |

**The daily number is the ticket's token** (the till's direction contract,
2026-11-03). "#0142" is set in Geist 700 with tabular figures wherever it
names a ticket, always in `fg`: never coloured, never boxed or put in a
chip. It leads the till's rail head (`text-number`, one hairline between it
and the table's name), is the largest thing on the paid panel after the
amount, names a counter, takeaway or phone ticket on the kitchen
(`text-ticket-name`) and on the pass (`text-title`), and prints at double size
on the KOT. A dine-in
ticket is named by its table on the kitchen and the floor (ADR-425) and
carries its number small beside the source.

Line height: the preset sets none, so a sentence takes the page's 1.5; a
label or title that can wrap is `leading-tight` (1.25), the kitchen's
lines 1.2, and large figures `leading-none`. Titles are a
weight, not a face (`font-title`, 650, and on the till `tracking-title`,
-0.01em, which the retired serif class carried until Task 23b8b): the same hierarchy holds two steps
smaller than the serif's did. `text-hero` retires with the login poster. The plan's names
`md`, `lg` and `xl` (17, 20, 24) are `text-lg`, `text-xl` and `text-title`
here, so the existing `text-lg` call sites keep their size.

### Floors (ADR-014, kept by ADR-425)

- Every tappable label 15px, form controls 16px (mobile Safari zooms
  below), sentence text 13px, uppercase meta 12px where nothing is tapped.
- **Text size per device** (Task 22a): Compact `0.93`, Regular `1`
  (default), Large `1.12`, set as `--text-scale` on the root; tap targets
  stay in px. Each size is `max(floor, size x scale)`: Compact shrinks
  titles, rows and
  totals, and never takes a label below 15px, a field below 16px,
  a sentence below 13px or meta below 12px. Chosen in the profile's menu
  and kept on the device (`till-prefs.ts`, `mez.terminal.prefs`, ADR-499):
  `data-text-size` on the root sets the scale in `tokens.css`.
- **What a fixed box holds at Large.** The rail's head, the ticket's
  number and its name in a rail of fixed px, holds its Regular size
  (`text-head-number`, `text-head-xl`, `text-head-title`) and still shrinks
  with Compact: "Takeaway" broke mid-word beside the number. A box sized
  for words is sized in em, so it grows with them. The kitchen's board on
  a till keeps Regular, and its tickets have their own three sizes.

## Shape

| Class | Value | Use |
|---|---|---|
| `rounded-tight` | 8px | Chips, tags, badges that are not counts, swatches |
| `rounded-ticket` | 5px (6 on Far) | The same, inside a kitchen card, whose chips are 17px tall |
| `rounded-button` | 10px | Buttons, segmented controls, keys |
| `rounded` | 12px | Tiles, cards, inputs, the ticket, rows that are tappable |
| `rounded-card` | 12px | The same; kept so the call sites need no rename |
| `rounded-sheet` | 16px | Sheets and dialogs |
| `rounded-pill` | 999px | Avatars, status dots, count badges. Never a button |
| `rounded-round` | 50% | The same, for a square box |

**Still pills, against the rule** (ADR-428, `KNOWN.md`): the till's
segmented controls inside a panel (the service type, the pay tabs, the
split, an item's course, the receipt's choice), a few buttons and options
(an item's quick notes, the payment's note, the Orders screen's View, the
back office's Till link, the connection's indicator) and the typed
quantity's bar. The rule stands and the build is to move: a pill is never
copied from these.

## Spacing

The steps are **4, 8, 12, 16, 24, 32**. Tailwind's other steps stay
defined so nothing breaks, and 2 is allowed for a hairline nudge, but new
work uses these six. Card padding 16 (12 under `short:`; the kitchen's
ticket `--ticket-pad` at its sides and nothing at its foot), rail padding 16,
page padding 24 in the back office, 8 between adjacent tap targets.

## Elevation

| Class | Paper | Night |
|---|---|---|
| `shadow-rest` | none (`0 0 #0000`) | none (`0 0 #0000`) |
| `shadow-card` | `0 1px 2px rgba(27,25,22,.06)`, with the card's `line` edge | none (`0 0 #0000`): the `line` edge alone |
| `shadow-modal` | `0 12px 32px rgba(27,25,22,.16)` | `0 12px 32px rgba(0,0,0,.45)` |
| `--shadow-edge` | `rgba(27,25,22,.12)` | `rgba(0,0,0,.5)` |

No shadow is written `0 0 #0000`, never `none` (Task 13b2, ADR-446):
Tailwind puts a shadow and a ring in one `box-shadow` list, and `none` in
a list voids it, ring and all. `--shadow-edge` is no class: it is the
scroll cue's shade (`ui/scroll-box.css`, ADR-484), a 16px gradient from it
to nothing at an edge of a table with more beyond it. One hairline and one shadow for a card, one shadow for a sheet. No glow
under the primary and no warm maroon shadows: `shadow-action`, defined as
nothing while it had call sites, is gone with the last (TECH-36, ADR-528). `--scrim` is
`rgba(27,25,22,.44)`, with no backdrop blur: a full-screen blur is the most
expensive thing a cheap tablet can be asked to paint.

## Layout

The layout is a function of the viewport, never of a named size (ADR-255).
Every column is a clamped share of the width; every grid is `auto-fill`
with a floor its content still reads at; `short:` (820px tall or less)
trims chrome and never text.

### Widths

| Token | Value | Class | For |
|---|---|---|---|
| `--side` | `clamp(11.5rem, 14vw, 15rem)` | `w-side` | A list of categories or views (191px at 1366) |
| `--rail` | `clamp(20rem, 26vw, 25rem)` | `w-rail` | The order, table and payment rails (320 at 1024, 355 at 1366, 400 at 1920) |
| `--panel` | `clamp(17rem, 23vw, 27.5rem)` | `w-panel` | The Orders screen's panel; the tender's keypad; the split's column |
| `--aside` | `clamp(18rem, 24vw, 23.75rem)` | `w-aside` | A back-office side column |
| `--tile` | `11.5rem` | `min-w-tile` | The register tile's floor: `repeat(auto-fill, minmax(var(--tile), 1fr))` |
| `--ticket` | 190, 236 or 300px, by the display's ticket size | `min-w-ticket` | The kitchen card's floor ("A kitchen card's three sizes"; `ticket-sizes.css`) |

### Rules

- **No fixed-width column in a `.tsx` file.** A column takes one of the
  widths above; a new kind of column adds a token here first.
- **Grids are `auto-fill`**, never a fixed count of columns.
- **A row of columns within a page stacks below `xl` (1280px)** unless
  every column still fits at 1024.
- **Below `xl` the register's category list folds into one row of
  category buttons above the grid** (48px tall, scrolling sideways if it
  overflows), so the tile grid gets three columns at 1024 with the rail at
  its full 320px. With the list beside the grid, 1024 has room for two.
- **The kitchen's pass is in a dock at the foot, one row at every width**
  (ADR-757): under `xl` its lesser buttons have their word under the glyph at 12px
  (ADR-771), upright its headings are glyphs, and the pass alone gives way: its tickets turn small, and "+7 more"
  opens them as a list (ADR-767).
- **A table wider than its card scrolls inside `ScrollBox`** (ADR-484),
  and says so: the column that names a row held in place, a shade on each
  edge with more of the table beyond it, and the box a region under the
  table's name that Tab reaches while it scrolls. Never a table cut at its
  card's edge with nothing to say there is more.
- **A table whose rows are acted on fits its card** (ADR-485): below the
  table's floor, measured on its card (a container query, since a side
  column takes width the viewport does not show), it is the phone's
  table: the name, the state and the "..." as columns, and the rest in
  lines under the name, nothing left out. Its box lets a row's menu hang
  out of the card and clips, with the cue, only a table that is wider
  than its card after all.
- **Chrome gives way before content.** Padding, gaps, a photo band and a
  header's height step down on a small screen; text sizes never do.
- **No decoration on a working screen.** No script lines, taglines, icon
  circles, watermarks or empty photo bands. The login keeps the mark and
  the venue's name; the paid panel keeps one line of thanks.
- **A phone's edges** (the guest app, `viewport-fit=cover`; ADR-396): a
  band with its own ground runs under the home bar and pads its content by
  `env(safe-area-inset-*)`; anything floating at the foot keeps at least
  the inset clear.

### Orientation

- **Portrait, below 900px wide** (a 10-inch tablet held upright): the
  till's rail folds into a sheet opened from a sticky bar at the foot that
  keeps the item count, the total, Send and Pay in view and never scrolls
  away; the tender stacks its pad under the amount; the tables screen
  lists; the kitchen board runs as many columns as its ticket size leaves
  room for (at 800, three on Compact and Regular, two on Far; ADR-754)
  with the dock one row. The
  back office keeps its phone layout; the guest app is portrait already.
  Where only a look changes, CSS says it with the `upright:` variant
  (`tokens.css`, beside `short:`); where what is drawn changes (the rail as
  a sheet, Task 22b2), the code asks the same question
  (`terminal/src/shell/widths.ts`). Both are in rem, as Tailwind's
  breakpoints are, and a test holds them together.
- **Too narrow, below 640px**: the till and the kitchen show one line,
  "Turn the tablet sideways, or open the back office", and nothing else.
  Three columns are never squeezed into a phone's width. Built in Task
  22b1 (`TooNarrow.tsx`): a media query in the code, not a variant, since
  nothing is laid out below it; the screens wait under the line, hidden,
  and no key reaches them.
- **A full top bar gives way, at any width** (Task 22b1, ADR-500): what the
  terminal's bar holds changes while the width does not (a guest asking, a
  print failed, the server gone, Large text), so it is measured and steps
  down until it fits (`terminal-shell.md` lists the steps). Each step is a
  variant beside `short:` in `tokens.css`, `fit-<step>:` (`fit-room:px-3`);
  custom variants are written after the breakpoints, so a step taken wins
  over `xl:` (ADR-382).

Task 22b builds both. A 2560-wide monitor needs no rule: Windows scaling
makes the browser see 1700 to 2048 CSS pixels, and the grids fill what
they see.

### Fit numbers

What a screen must hold without scrolling, checked by eye before a task is
ticked (a demo venue from `mez setup -demo-menu` in a scratch data
directory, a scripted Chromium). Every task checks 1024x768, 1366x768 and
1920x1080; Tasks 22b and 23 add 1280x800 and 800x1280.

| Screen | 1024x768 | 1366x768 | 1920x1080 |
|---|---|---|---|
| Register tiles in view (of the demo's 18) | 12, 3 columns | 18, 4 columns | 18 of 18; 30 for a larger menu, 6 columns |
| Order lines in view, collapsed | 5 | 7 | 7 or more |
| Tender | one screen | one screen | one screen |
| Kitchen tickets, whole on page 1, of a rush of thirteen on Regular (measured, Phase 21 Task 23) | 10 | 13 | 13, and 23 of a rush of twenty-three |

The arithmetic behind them. Till at 1366: 1366 less the side (191) and the
rail (355) leaves 820, less 32 of padding, which holds four 184px tiles and
three 8px gaps (760). At 1024 the categories fold (above), leaving 680 for
three columns. Kitchen: the width less 16 of padding, in as many columns on
the `--ticket` floor as it holds, 8px apart, so on Regular (236) 1366 is
five of 264px, 1024 four of 246, and 1920 six of 270 once All day's open
panel (236 and its gap) is off it.

**The ticket's height** is what it holds: on Regular a band of 62px, a
dish's row 48 at least, and 56 for the button with its room, in a board of
about 655px at 768 tall. A ticket of one dish is about 170px, of three rows
with an allergy about 290. When a fit number fails, the chrome gives before
the type, within a size; a screen that must show more is set to Compact
(ADR-752). Before 2026-12-31 the type was held and the number of tickets
dropped: that card's arithmetic is in ADR-444, ADR-506 and ADR-585. Every
size at every screen is in `screens/kitchen-display.md`.

## Touch sizing

| Token | Value | Rule |
|---|---|---|
| `--tap-min` | `48px` | Anything tapped during service |
| `--tap-charge` | `56px` | The charge button (the kitchen card's took `--tap`, 48px, ADR-585) |
| `--tap-gap` | `8px` | Between adjacent tap targets |

Mouse-and-keyboard screens in the back office may use 40px (`md`) and
32px (`sm`) buttons. No hover-only affordances, no drag as the only path.
Density comes from chrome, shapes and content, never from targets or
labels.

## Buttons

| Variant | Look | For |
|---|---|---|
| `primary` | `accent` fill, `accent-fg` text | The screen's one commit: Pay, Save, Confirm |
| `secondary` | `raised` fill, `line-strong` edge, `fg` text | Everything reversible beside it: Print, Send beside Pay, Cancel |
| `ghost` | `fg` text, no edge; `sunken` on hover | Navigation inside a panel, inline actions |
| `danger` | `danger` ink on its tint | Void, refund, remove. Always confirmed |
| `tint` | `fg` text on `sunken` | An add repeated down a list (the guest's Add on every dish), where a fill on each would outweigh the screen's one primary |

All `rounded-button`. Sizes: `charge` 56, `tap` 48, `md` 40, `sm` 32 (44
under a coarse pointer, where a finger taps it: BO-36, ADR-525). A
count on a button (Send's unsent items) is a `highlight` badge with
`highlight-fg` text.

## Logo

The table mark: a mustard top over two arches, with the wordmark. Never
redraw or stretch it. The files in `web/shared/brand/` are the brand's:
the arches and wordmark in the mez green `#2F4A2C` on paper and in
`#F4F1EA` on night, the top in `highlight` mustard. The logo is the one place that
green and Fraunces appear. Minimum mark size 20px. The mono files are for
thermal printers.

## Icons

Lucide line icons in `currentColor`, 1.75px stroke, round caps and joins,
on a 24px grid (ADR-405); 18px in a button, 20px in navigation. A label
beside the icon, always, except where the word is universal and sits in
the accessible name (close, a stepper's minus and plus). Never filled,
except status dots and the diet mark: a square with a dot for veg and
vegan, a square with a triangle for non-veg, as FSSAI marks them, and the
non-veg square with a ring (a dot drawn as an outline) for egg, which FSSAI
counts non-veg (ADR-623), so shape tells them apart as well as colour
(ADR-389).

## From the old roles

What each role of `tokens-mez-2026-10.md` becomes, so Task 2a can change
values without renaming call sites, and each screen task can clean up the
ones it touches.

| Old | New |
|---|---|
| `accent` (green) | `accent` (ink): every primary turns ink in Task 2a |
| `accent-tint` (green tint, selected rows) | `selected`; the alias is gone from the code since Task 23c (ADR-530) |
| `attention`, `-hover`, `-fg`, `-text`, `-tint` (terracotta) | retired; Task 2a pointed them at `accent`, `accent-hover`, `accent-fg`, `fg`, `sunken`; gone from the code since Task 23b8b (TECH-36, ADR-528) |
| `highlight` (mustard) | `highlight`, with `highlight-fg` now ink |
| `fg-heading` (maroon) | `fg` |
| chip tone `accent` (Late) | chip tone `danger`; `accent` gone from the code since Task 23c |
| `font-serif` (Fraunces) | retired; titles are `font-sans` at 650; gone from the code since Task 23b8b |
| `font-mono` (Archivo, the numeral face) | `font-sans`, since every root sets tabular figures; Task 2a pointed the class at Geist, and Task 23b8b took it out of the code |
| `font-script` (Caveat) | retired, and gone from the code |
| `text-meta` 11px, `text-xl` 22px, `text-total` 32px | 12px, 20px, 28 to 32px |
| `text-hero` | retired, and gone from the code since Task 23c |
| `rounded` 14, `rounded-card` 20, `rounded-sheet` 24 | 12, 12, 16 |
| buttons `rounded-pill` | `rounded-button` (10px) |
| `shadow-action` | none, and gone from the code (Task 23b8b) |

## Implementation

- `web/shared/tokens.css`: every value above on `:root`, and the roles that
  `[data-surface="paper"]` and `[data-surface="ink"]` resolve.
- `web/shared/tailwind.preset.ts`: exposes the roles only, replacing
  Tailwind's default colours, sizes, radii and shadows. Never raw hex.
- `web/shared/tokens.test.ts` holds every quiet ink (`fg-3`, each status
  ink, `highlight-text`) to 4.5:1 on `canvas`, `raised`, `sunken`,
  `selected` and every tint, on both surfaces.

Components reference Tailwind classes only. A raw hex value in a `.tsx`
file is a bug.
