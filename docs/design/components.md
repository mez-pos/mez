# Components

The shared primitive inventory. Built in Phase 05. Every screen after that is
assembled from these — if a screen needs something not listed, add it here in
the same task, don't invent a one-off.

## Primitives (Phase 05)

| Component | Notes |
|---|---|
| `Button` | variants: primary (ink, light on dark at night: the screen's one commit), secondary, ghost (ink text, the well on hover), danger (red on its tint), tint (ink on the well, for an add repeated down a list). `rounded-button` (10px), no glow. sizes: sm (32px), md (40px), tap (48px, the default), charge (56px). Labels are 15px at every size and never wrap. `buttonClass(variant, size)` is its look for a link (ADR-406). The first language's `attention` variant is gone (ADR-428) |
| `Money` | renders an `Amount`. Tabular (every root sets it), right-aligned, currency-aware. **The only way money is ever rendered.** `variant="total"` is the one total on a screen, Geist at 700; `display` the tender's sum to collect; `heading` a figure at a section title's size. Negative uses U+2212 |
| `Qty` | tabular, in one stepper at the button's 10px corners, with +/− tap targets. Reports the next value; holds none |
| `StatusChip` | colour **and** word. Takes `{ kind, status }` from `web/shared/ui/status.ts`: kitchen, order, payment or line. Never free text. 8px corners, a dot, the word in the meta caps (12px, 600, `.06em`): a chip is read, never tapped. Late is `danger` (ADR-425) |
| `Card` | a white card on the stone canvas, one hairline and one faint shadow, 12px corners; padding 16 (12 under `short:`). At night the hairline alone carries the edge |
| `Sheet` | bottom sheet on touch, side panel on desktop. Decided by `pointer`, not width. Escape, close control or scrim closes it; one that holds something typed or chosen (`holdsForm`: an approval, a note, a line being changed) is not closed by the scrim (TECH-9, ADR-387). Its panel pads by a phone's safe-area insets, so its foot clears the home bar (GST-6, ADR-396) |
| `Modal` | confirm, form. Escape and a visible close, always. The scrim does not close it. `Confirm` is the yes/no form; its icon (a destructive confirm's) stands bare in red above the title, never in a circle. A body that fails to draw shows "This window failed to draw" with Try again and Close in place of body and footer; the title and Close stay (TECH-8, ADR-402). Both are `useDialog`'s: a dialog taken away open gives the focus back to where it was (TECH-32), and a field marked `data-autofocus` has the focus as it opens, not the close X; a back office `FormModal` opens on its first field at a desk (BO-46, ADR-527) |
| `NumPad` | for amounts and PINs. Keys are 56px, at the button's 10px corners. Money is keyed as it is said (ADR-568): `layout="decimal"` has the point where a count's `amount` has 00, so 2, 0, 0 is ₹200 and 1, 2, point, 5 is ₹12.50; `moneyPad` picks the layout for a currency, `keyAmount` does the arithmetic (`numpad-keys.ts`), and `<Money typed>` shows "₹12." as it was keyed. A count (notes of a kind, a PIN) is keyed digit by digit. A sheet whose pad is the one thing typed there (the discount, a refund by amount) puts `PadKeys` beside it, so a PC's keyboard keys the pad from anywhere on the sheet (ADR-569). `size="signin"` is the sign-in screen's (keys 48 to 76px with the screen's height) and `action` its twelfth key, Login (ADR-406) |
| `SearchField` | debounced, clearable, keyboard-dismissible. Escape clears, Enter reports and blurs |
| `DataTable` | back office only, imported from `ui/DataTable`, never the index. Sortable, cursor-paginated; the owner fetches. Drawn in a `ScrollBox` |
| `ScrollBox` | `ui/ScrollBox.tsx`, back office and the Z-report only, never the index: every table that can be wider than its card is drawn in one (ADR-484). The first column is held in place (`hold={2}`: the first two, where a rank comes before the name), a 16px shade lies on each edge with more of the table beyond it, and while it scrolls it is a region named after its table that Tab reaches and the arrow keys move. A table that fits gets none of it. What is not a table, a grid of cells (the floor plan, BO-33), holds nothing (`hold={0}`): the box draws the near shade as well as the far one, and is no region and no tab stop, its cells being the grid's own (ADR-525). Once scrolled, its rows take the ground behind the table (`ground`: the card's, or `"page"`'s) unless they have their own (`scroll-box.css`). `clip="when-wider"` (ADR-485), for a table whose rows have a "...": the box lets the menu hang out and clips only once the table is wider than it, then says `data-clips` for a height the menu opens in |
| `Toast` | transient. Never for errors that need a decision: it has no danger tone. Good news is the ink fill, a warning the warning chip's fill and ink with no stripe (ADR-390), the rest a plain card; each floats on the sheet's shadow. It may carry one button that takes back what it says (**Undo**), and then stays 8 seconds (ADR-387) |
| `EmptyState` | icon (bare, in the quiet ink: no circle), one line, one action |
| `Timeline` | renders an order's event stream. Every event type has words, or the build fails |
| `Logo` | the table mark and wordmark, inline, in the surface's colours. `variant="mark"` is the table alone |
| `Meta` | the small-caps trail: `TERMINAL · REGISTER`. Items in ordinary case, uppercased by CSS |
| `focusButton`, `focusField`, `selectedRing` | `ui/focus.ts`: the one focus rule (ADR-403, ADR-428). Every pressable thing takes `focusButton` and every field `focusField`: the same 2px ring, 2px off the edge, blue on paper and mustard at night. A chosen tile or option takes `selectedRing`, a 2px ink ring inside its edge. A test fails on a second focus colour or width |
| `fieldClass`, `inputClass` | `ui/field.ts`: every field's look, and the one-line 48px field. A field is `cx(fieldClass, its size)`, never its own border and focus (ADR-406). Its edge is `line-field`, 3:1 on every ground (TECH-33, ADR-528) |
| `Checkbox` | `ui/Checkbox.tsx`, back office only, never the index: the browser's box ticked in ink, the kit's focus ring, 20px; the label round it is the 44px tap target (TECH-34, ADR-528) |
| `Switch` | `ui/Switch.tsx`: the word, the sliding track (ink when on), and On or Off said; `inline` or `row`, or `word`, no track, On in green or Off in the quiet ink beside the word ("Sound On", the kitchen's foot, ADR-443). The knob reads on both tracks on both surfaces. The only `role="switch"` (ADR-406) |
| `pillClass` | `ui/pill.ts`: a toggle or tab, `{ size: "md" | "tap" }`, at the button's 10px corners, the chosen one filled in ink. The name is the first language's (ADR-406, ADR-428) |
| `stroke` | `ui/stroke.ts`: an icon's stroke when it is not the default: `hairline`, `large`, `bold` (ADR-405). Never a number |
| `radioGroup` | `ui/radio-group.ts`: spread on any `role="radiogroup"` of radio buttons. One tab stop on the chosen radio; arrows, Home and End choose, past a disabled one (TECH-20, ADR-403) |
| `tabList` | `ui/radio-group.ts`: spread on a `role="tablist"` of tab buttons, moving as `radioGroup` does; each tab `aria-controls` the one panel its list shows, `role="tabpanel"` labelled by the tab shown (`tabIds`). A list drawn afresh with its panel loses the focus, so the tabs stand outside what is keyed (TECH-27, ADR-527) |
| `ErrorBoundary` | where a screen's failure stops (TECH-8, ADR-402), imported by path. `size`: page (around an app or a screen with no shell: a card and Reload), region (a card with Try again and Reload, inside a shell, or in a `frame` of its own, as the order rail's column), modal (inside `Modal` and `Sheet`, already). `where` names it in the report the server logs; `resetKey` clears it; `onRetry` reads afresh before Try again draws (`useFreshRetry`); `line` is a place's own words. `RouteBoundary` (`web/shared`) is the route's, cleared by the address |

Built primitives live in `web/shared/ui/` and are exported from its
`index.ts`. The dev-only gallery at `/gallery` in the terminal shows each one
on paper and at night, with the toggle, the switch, the fields, selection against focus and the type scale (Phase 19 Task 2b).

`pillClass` (`web/shared/ui/pill.ts`) is the toggle and tab look: a
button's shape, the chosen one the ink fill. Filters, view switches and area tabs use
it; an option inside a form is a tinted card instead, with a radio's dot
so the choice is never shown by colour alone (`CardChoice`, SET-9).

## Composites (built inside their own phase)

| Component | Phase |
|---|---|
| `ItemGrid`, `ModifierSheet`, `CartPanel`, `TicketList` | 06 |
| `TenderPad`, `SplitPanel`, `InvoicePreview` | 07 |
| `FloorPlan`, `TableTile`, `KDSTicket`, `StationColumn` | 08 |
| `ShiftSummary`, `BlindCountPad`, `ZReport` | 09 |
| `MenuEditor`, `ItemForm`, `ReportChart` | 10 |
| `GuestMenu`, `GuestCart`, `GuestTracking` | 11 — guest bundle only, no shadcn |

## Screen spec template

Screen specs are written **lazily**, at the start of the phase that builds them,
into `docs/design/screens/<surface>-<screen>.md`. A spec written months before
its implementation is stale fiction.

When a phase task says "write the spec for X", open the matching file in
`docs/design/reference/`, look at it, and write:

```markdown
# <Surface> — <Screen>

## Purpose
One sentence. What the person using this is trying to do.

## Layout
Regions, top to bottom. Which are fixed, which scroll.

## Data
What it reads. Which API endpoints. What it subscribes to over WebSocket.

## Interactions
Each action → what it does → what event it emits → what changes on screen.

## States
Loading, empty, error, offline, permission-denied.

## Constraints
Anything beyond the global rules. Minimum sizes, what must stay visible while
scrolling, what must work one-handed.

## Reference
Path in docs/design/reference/ this was taken from, and any deliberate
departure from it.
```

## Departing from the reference design

The generated design is a starting point, not a contract. Some screens are good;
some are not. When implementing:

- **Keep** the tokens, the touch rules, the paper and night split, the one-primary rule,
  the metadata trail, the tabular-numbers rule. These are the good part.
- **Change** any layout that fails a real service constraint — too many taps to
  fire an order, a total that scrolls off screen, an action hidden behind hover.
- **Record** the departure in the screen spec under Reference, one line, so it
  isn't relitigated later.
