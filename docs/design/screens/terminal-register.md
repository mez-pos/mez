# Terminal: the order screen, and the item modal

Where an order is taken: find a dish, add it, see the order and its total, and
go on to Save or Pay. Built in phase 06, rebuilt from D03 and D04 in the
rebuild's Tasks 5 and 6 (ADR-151, ADR-153, ADR-154), and its menu redrawn to
T04 in Phase 19 Task 4 (ADR-430). `web/terminal/src/register/`:
`OrderScreen.tsx`, `CategorySidebar.tsx` (with `CategoryStrip`),
`MenuHeader.tsx`, `ItemGrid.tsx` with `press.ts` and `use-press.ts` (the
hold), `OrderRail.tsx` with `RailLines.tsx`, `RailFooter.tsx`,
`OrderTotals.tsx`, `ServiceControl.tsx` and `MoreActions.tsx`,
`ItemModal.tsx`, and the sheets. At `/pos`.

A waiter's is the same screen rearranged (T02): `waiter-order.md`.

## Purpose

Take what the guest asked for in as few taps as the dish allows, with the
order's total in view the whole time.

## Layout

Three columns inside the frame (`terminal-shell.md`) from `xl` (1280), two
below it. Only the tiles and the order's lines scroll. The categories take
`w-side` and the rail `w-rail` (tokens.md, "Layout"); the menu between them
is what gives. On a screen 820px tall or less (`short:`, the 1024x768 tablet
and the 1366x768 till) the chrome closes up and the type does not (ADR-381):
see "At 1024x768 and 1366x768" below. Since Phase 19 Task 4 (ADR-430) the
menu is T04's: name-and-price tiles, one target each.

- **Categories:** **All items**, **Popular** when the menu marks anything
  popular, then each category in menu order: the name and its count in
  tabular figures, 48px, the chosen one in ink. No icon: one guessed from
  the name told nobody anything.
  - From `xl` they are a list down the left, `w-side`, stacking and
    scrolling down, never sideways, with the shift's start, the venue and the
    version at its foot (`TillFoot`, ADR-429).
  - Below `xl` they fold into **one row of buttons above the tiles**
    (`CategoryStrip`), which scrolls sideways when it overflows and brings
    the chosen one into view. Beside a 184px list a 1024 screen holds two
    columns of tiles; above them, three (ADR-426). The foot becomes one line
    after the last tile ("Shift open since 1:13 PM · Corner Cafe · mez
    v0.2.0"), there when looked for, never taking a row of dishes.
- **The menu, the rest:**
  - **The head, one row:** what is showing ("All items", a category's name,
    "Search results") at 24px with how many ("18 items") beside it, then the
    search ("Search the menu", at every width: it stood over the categories
    until they folded), **Veg only**, and **Diet**. Veg only is the filter an
    Indian cafe uses, so it is one toggle, in ink while on, and it takes a
    vegan dish too: it wears the same green mark. It never takes a dish
    marked egg (ADR-623). The five filters, **Veg**, **Non-veg**, **Egg**,
    **Vegan** and **Gluten free**, wait behind Diet, which opens them under
    it (a tap elsewhere closes them) and speaks for the four beside Veg:
    "Diet", "Diet: Egg", "Diet: 2 on", in ink while any of
    them is on. Veg's state is its toggle's, so the two never say the same
    thing side by side.
  - **The tiles**, `repeat(auto-fill, minmax(var(--tile), 1fr))` (the
    `--tile` floor, 184px), gap 8px (12px from `2xl`): three across at 1024,
    four at 1366, six at 1920. A tile is 96px: the diet mark (a dot or a
    triangle, ADR-389) and the name, two lines at most, at the top; the price
    (what one will be rung at on the order in front: the dish's, with its
    packing on a takeaway or a delivery, ADR-630)
    at the foot with the dish's shortcode beside it in a quiet tag ("FC",
    only when the menu gives it one, ADR-436) and "GF" for a gluten-free
    dish, and at the right,
    in quiet 13px, **"Pick bread"** when a tap cannot ring the dish up as it
    is (a required group with no default; "Pick 2 choices" for more). A
    dish whose choices a tap does not ask for has a quiet sliders mark by
    its name, "Hold for choices" (ET-10, ADR-575). Once
    the dish is on the order, how many stands in an ink badge on the tile's
    top-right corner, counting what is on its way to the server and leaving
    out what is voided or refused. No description, no choice count, no crown:
    Popular is a category. **Photos are the venue's choice**, "Show photos
    on the till" in the back office (off): when on, a dish with a photo wears
    it as a 64px band on top, a dish without one is a plain tile, and the
    name and price sit at the tile's foot so a row lines up either way.
- **The order rail, `w-rail`, chrome:**
  - **The head** (T04, ADR-432), one row: the order's daily number first,
    "#0142" in `text-number`, ink, bold and tabular (ADR-426, ADR-431),
    nothing for an order from before numbers; one hairline; where the order
    is ("Table T4", "Table T4 + T7", "Takeaway", "Delivery") at 20px, 24px
    from `xl`, wrapping to two lines rather than being cut (TBS-13), or
    **Pick a table** for a dine-in order with none; under it, in quiet 13px,
    when it was opened and how many guests ("1:32 PM · 2 guests"). Not how it
    is served: the title says that, a table's order is always dine-in
    (ADR-146), and on the 355px rail "Dine-in" again cut the line short. The
    guests are words, not a button: no event changes them once the order
    opens. Then the **...**, 48px with 10px corners, the open orders'
    count as an ink badge on it. A waiter's head is the number, the table
    and the "..." alone: the top bar says the rest.
  - **How it is served:** Dine-in, Takeaway, Delivery as one segmented
    control, 48px, the chosen one green. Once the order is open the other two
    are dimmed and the reason is written under them: "Set when the order
    started." (TILL-10).
  - **A saved order**, on hold: the Held chip, "Saved: nothing can be
    added." and **Resume**.
  - **The lines** (T04, ADR-433), scrolling, each one collapsed row: how
    many ("2×"), the name at 17px, its choices, notes, course (the waiter's)
    and discount in one quiet 13px line under it, a removal or an allergy
    marked under that as the kitchen marks it (ET-13, ADR-582: "No onion"
    red with a stop sign, "NUT ALLERGY" in bold capitals in a chip of the
    danger tint with the warning glyph; a voided line's stay in its struck
    line), what it comes to, and
    under the price where it stands with the kitchen: "Sent 1:34 PM" quiet
    (when the ticket that took it went), "Not sent" in mustard with a hollow
    mark (Send will take it), "Waits for Dessert" quiet (a course still to
    be fired: Send does not take it, so "Not sent" would ask for the wrong
    button), or Ready in green on the pass. A voided line stays, struck
    through, with its chip and reason; a comped one has its chip. A line
    taken off with the bin before the kitchen had it folds to one quiet
    row, "1× Mango Lassi removed", with **Undo** while nothing has been
    rung after it, which rings it up again (ET-7, ADR-575). No diet
    mark: the name keeps its width. A line still on its way to the server is
    faint with "Adding"; one the server refused says "Not added" in danger,
    with **Retry** and **Remove**.
  - **One line open at a time.** A tap opens it on the well's ground and
    brings it into view; a second tap, or opening another, closes it. Under
    it: the stepper while the kitchen has not seen it ("×2 with the kitchen"
    once it has), **Note**, which opens the line's sheet (below), a square
    **%** for its discount from `xl`, and the bin at the right, danger on its
    tint: remove before the kitchen, Void after. On the 320px rail at 1024
    the stepper, Note, the % and the bin do not fit one row, so the discount
    is in the sheet there. Comp and changing its choices are in the sheet.
  - Under the lines: each note on the order, then one quiet row, **+ Note for
    the whole order**.
  - **The foot, never scrolls** (T04, ADR-432): the totals, folded (below);
    then a row of three at 56px. **Print**, a square with the printer, prints
    the bill before payment (ADR-434): "BILL - NOT A TAX INVOICE", no
    number. Shut, its title says why: "Nothing to print yet.", "Paid:
    reprint the invoice from Bills.", "Resume this order to print its
    bill.", "Wait for every item to be added." **Send**, with how many lines
    wait for the kitchen in a mustard count (its icon from `2xl`), and
    **Pay**, the one primary in ink, the rest of the row (what is owed and
    its arrow from `2xl`: beside Print and Send at 1024 the word alone fits,
    and the total is just above it). Send stays in its place with nothing
    waiting, shut, so Pay never moves under a thumb. Under them one sentence
    in quiet 13px: why Pay is shut ("Nothing to pay yet.", "Resume this
    order to pay it."), or, on a counter sale with lines waiting, "Paying
    sends 3 items to the kitchen." (ADR-383; TILL-50): every line still to go,
    every course, a later one named, "2 items go to the kitchen with the
    payment, Dessert included." (ADR-509). Save is under the "..."
    as **Save for later**. A waiter's foot is **Save** and **Send to
    kitchen**; the waiter prints the bill from Bill and pay.

**The totals** (`OrderTotals`, shared with Tables): with discounts, Items,
Line discounts and a row per order discount with its reason; Subtotal; a row
for each tax the server names ("CGST 2.5%", "SGST 2.5%"), or one "Tax"; Paid,
once anything is; then a rule and **Total**, or **Balance**, at 28 to 32px as
the one total on the screen. **On the rail they fold** (T04, ADR-432):
Subtotal and the tax rows are one line, "5 items · incl. GST" and the tax,
48px, which opens them out under it; a venue that charges no tax shows "5
items" alone. The count is lines, a voided one aside, as Send and the
payment screen count them.
Discounts, the rounding and what is paid keep their rows: a manager takes a
discount off from here.

### At 1024x768 and 1366x768

Both are `short:`. The aim (tokens.md, "Fit numbers"): 12 dishes at 1024
and the demo's 18 at 1366, and at least four order lines of a six-item order
at 1366, with no label cut off at 1024 (TILL-2, TILL-3).

- **The menu:** the head is one row at both, and below `xl` the category
  strip is the row under it. Measured on the demo menu (2026-11-03): at 1024,
  three columns of 219px tiles and 15 dishes in view; at 1366, four columns
  of 191px and all 18; at 1920x1080, six of 195px and all 18.
- **The rail's head** is about 70px: measured 73 at 1366, 69 at 1024 and 85
  at 1920 (2026-11-03). Once the order is open the
  service row gives way: the title already says how it is served (an order
  at a table is always dine-in, and takeaway and delivery have no table), so
  a chip beside it would repeat it. Before the order opens the row stays, as
  it is how the service is chosen.
- **A line** is 61px collapsed. Measured on a table's order of eight lines
  (2026-11-03): seven in view at 1366 and at 1024 (the fit numbers ask 7
  and 5), all eight at 1920. A line whose choices or note run to two lines
  at 1024 is 79px.
- **The foot** is about 210px at both: the folded totals, Send and Pay, and
  its sentence. At 1024 Send is 128px and "Pay ₹290.00" has the rest.

**The "..." menu** holds what the design draws no button for: **Open orders**
with the count open, **Save for later** (the till's; shut, with why, when the
order is not open), **This order's history**, **Discount the order**, **Bill
to a buyer** (**Change the buyer** once one is named; shut, with why, only
while nothing is on the order; ADR-638), **Fire
course N** when a course is held back, **Today's orders**. The count is also an
ink badge on the "..." button, and in its name ("More actions, 3 open
orders"), so it is not hidden (TILL-9, ADR-393). T04 drew it as a "4 open"
button of its own; beside the number, a table's name and the "..." it left
the name about 65px even on the widest rail, 400px at 1920 (ADR-432). A dish tile is announced as
it reads, name first: "Club sandwich, ₹320.00, non-vegetarian, pick bread, 2
on the order" (TILL-14); one whose stock has run out says so after its
marks, "..., none left: Bread slices, 2 on the order" (ADR-619); a sold-out
one, by hand or by its stock, "Latte, sold out".

### Upright, below 900px

A 10-inch tablet held upright (800x1280; tokens.md, Orientation; Phase 19
Task 22b2, ADR-501). The menu takes the width and the order is a bar at the
foot that never scrolls away; the rail opens from it as a sheet.

- **The menu:** the categories as the strip, four columns of tiles at 800,
  all 18 of the demo's dishes in view.
- **The bar** (`RailFooter` with `summary`), 81px, 109 with its sentence:
  one button with where the order is and its count over what it comes to
  ("#0142 Takeaway · 2 items" over "₹200.00", and a panel icon), which opens
  the sheet; then **Print**, **Send** with its count, and **Pay**, 176px at
  the far end, so it never moves under a thumb; under them the rail's
  sentence ("Paying sends 2 items to the kitchen.", with a later course "..., Dessert too.": one line, TILL-50). A waiter's is
  the button, **Save** and **Send to kitchen**, whose confirmation shows
  from the bar as from the rail.
- **The sheet** (`RailSheet`): the rail itself, its head, lines and foot,
  down the right-hand side at 400px over the menu, with **Close** at the end
  of its head; a tap on the scrim or Escape closes it too. A line's sheet,
  a discount, the order's note, the open orders and the history open over
  it and close back to it. Pay leaves for the tender as from the rail.
  Turned sideways and back, it is as it was.

At 900px and wider nothing changes: 1280x800 is the rail beside the menu.

## The item modal (D04)

The item dialog (T05, Phase 19 Task 7, ADR-435): across the middle, up to
720px wide, with no photo pane at any width (the tile has the photo when the
venue shows them, ADR-430).

- **The head, one line:** the diet mark, the name at 20px, the description
  in quiet 13px cut to the line, the price (with its packing on a
  takeaway or a delivery, as the total is, ADR-630), and Close. No Popular pill: the
  dialog is for ringing a dish up, not choosing one.
- **Each group of choices** is a row: its name, then a chip in the meta caps
  that says what it asks, "Required · pick 1", "Required · pick 1 to 3",
  "Optional · up to 2" or "Optional · any", and "Optional" alone over a
  single choice, which is taken or not (ET-15, Phase 20 Task 53). A required group's chip is
  mustard until it is met, then green; an optional group's is quiet until
  something is picked, then green. Under it the options as 48px rows, three
  across at every width: the radio or the box, the name, and what it adds
  ("+₹40.00"). The chosen row is the selected tint with an ink edge. A
  removal or an allergy, by its kind, has its glyph and red words chosen or
  not (a stop sign; the warning glyph, bold, and "Allergy:" before a name
  that does not say it), and chosen its row is the danger tint with a red
  edge. Its name is never cut, where a plain choice stops at two lines
  (ET-13, ADR-582). A choice sold out by its stock (ADR-618) is hatched as
  a sold-out tile is, its name struck, and the "Sold out" chip where its
  price was; it cannot be picked, and a default that is sold out starts
  unchosen. A line being changed keeps the choices it has whatever their
  stock, as the server does. A choice whose stock has run out but sells
  says "None left: Oat milk" under its price in mustard (ADR-619), as the
  head does after the description for the dish's own.
- **Course**, a segmented control on one row with its label, for a new line
  on a menu with more than one course.
- **Quick notes:** the venue's chips (Settings, On the till; four by default:
  "Extra chilli", "Less spicy", "No onion", "Pack to go"), 48px pills that
  toggle, above a one-line **Note for the kitchen**. The kitchen reads the
  chips in the venue's order, then what was typed: "No onion, Pack to go,
  well done". Up to 200 characters together.
- **The foot:** a reserved line for what is in the way; the stepper (1 to
  99); **Cancel**; and **Add to order · ₹240.00**, or **Save changes ·
  ₹240.00** for a line being changed, with the line's price live.

The head and the foot stay in view and the choices scroll between them only
when they must: a dish with three groups (Cappuccino, Cold coffee) fits 768
high with nothing to scroll.

## Sheets

Side panels on a desktop, bottom sheets on touch; one at a time.

- **A line** (Note on the open line): the stepper, or "2 × with the kitchen: void to
  change"; its notes and a field to add one; **Modify** (opens the item
  modal on the line), **Discount**, **Comp**, and **Remove** (rung up by
  mistake)** before the kitchen has it, **Void** after. **Save**, or **Done**
  when nothing changed.
- **Void, Comp, Discount** (`ApprovalSheet`): first what and why, a reason
  from a fixed list, and for a discount Percentage or Amount keyed on the
  pad as it is said (ADR-569): 1, 0 is 10% or ₹10, the point starts what
  comes after it ("12.5%", "₹12.5" as keyed), and a PC's keyboard keys
  the pad from anywhere on the sheet. A percentage says under it what it
  takes off, "₹107.00 off", worked out as the server works it: of the
  line's price, or of the order less its line discounts, rounded half to
  even (Phase 20 Task 46, ADR-665). Past what it may be, the figure
  stands and the sheet says why it cannot go ("That's more than it's
  worth.", a percentage too, where a discount already on leaves less).
  Then "Who is approving this?": only those whose role gives
  the approval are listed, nobody chosen, so the one approving taps their
  own name (ADR-570); their PIN, the pad brought into sight when a name is
  chosen; and the last button names the discount and what it takes off:
  "Apply 10% discount, ₹107.00 off", or "Apply ₹12.50 discount".
- **Note on the order:** "Everyone working this order sees it", up to 200
  characters, **Add note**.
- **Bill to** (Phase 20 Task 36d1, ADR-633, 8; ADR-638; `BuyerSheet.tsx`,
  `buyer-logic.ts`): who the bill is to, taken before the payment that
  issues the invoice. Opened from "..." here and from the pay screen's
  summary. Three boxes, each with its label above and a line under it:
  **Name** ("The company or person the bill is to."), where the sheet
  opens; the buyer's number under the word the order sends for one
  (**GSTIN**: "If the buyer is registered. Leave it empty for a name
  alone."), shown in capitals as it is kept, and no box where the order
  sends no word (a venue with no tax, US sales tax); **Address** ("A few
  short lines. May be left empty."), three rows. The foot: **Bill to this
  buyer**, shut until there is a name; on a bill that names a buyer,
  **Save the change**, shut until something differs, and **Take the buyer
  off** beside it. Enter in the name or the number saves. The server
  checks everything, the number's check digit too, and what it refuses is
  said in its words in red under the box it is about, in place of that
  box's line, the box edged in red: "That number does not look right.
  Check it with the buyer and key it again.", "The address is up to 3
  lines of 48 characters.", "That is this venue's own number, not the
  buyer's."; the refused box takes the cursor, and typing in it takes the
  words away. Any other failure is in the till's words at the foot. The
  order is live under the sheet: with nothing typed the boxes follow a
  buyer named on another screen, and with something typed they keep it
  under a mustard line, "Another screen has since named Third Co on this
  bill. Saving puts what is typed here in their place." Spaces, a blank
  line and the number in small letters are no change, and leave Save
  shut. Something typed and not saved keeps
  the sheet open against a tap outside it. **A bill that takes no
  buyer** has no boxes: "This bill is invoiced. To name a buyer on it,
  credit it in full and ring it again." (with a buyer named: "...To
  change who it is to, credit it in full and ring it again.", and under
  it who the bill is to, with the address), "This order is saved. Take it
  up again first, then name the buyer.", or "This bill is closed. A buyer is named
  before a bill is paid."; and **Close**.
  **It offers the buyers the till remembers** (Phase 20 Task 36f2,
  ADR-642, ADR-643; `buyer-offers.ts`, `use-buyers.ts`): once two
  characters are typed in the name or the number and the typing pauses,
  a short list under that box, "Invoiced before": each a button of a
  row's height with the name in semibold and under it the number after
  the order's word for it, a dot, and the first line of the address
  ("GSTIN 27AAACB1234C1ZF · 14 MG Road"); five at most, the most lately
  invoiced first, the last answer kept while the next comes. A tap
  fills the three boxes and puts the cursor on the sheet's button; it
  names nobody until that button is pressed. A buyer the boxes already
  hold whole is not offered, and a list is always held to what the box
  says now, never an answer to something typed a moment before. Where
  the tap took away something typed in another box, a line under the
  name says "The boxes were filled from an earlier invoice." with
  **Put back what was typed**. Offline or refused there is no list and no
  word of it: the sheet is as it is without. For whoever keeps the
  venue's settings alone, **Forget** beside each row, which asks in the
  row, "Forget Acme Traders? The till stops offering them. Their
  invoices stay as they are.", **Keep** (where the cursor is put) and
  **Forget** (danger), before it is done; the row goes at once, the
  cursor returns to the box, and a failure is said at the sheet's
  foot.
- **Orders:** every order not closed, oldest first: where it is, a Held or
  Settling chip, its daily number leading the row ("#0142 Counter", ADR-431, nothing for an order from before numbers), when it was opened ("Opened 12:40 PM", never its id, TILL-8; "Opened 3 Apr, 9:40 PM" for one opened before today, ADR-577), its item count, its balance (the total until paid in part, ADR-577), and how long it has run; a
  Late chip and terracotta time past the venue's limit (20 minutes by
  default); "On screen" on the one in front. The sheet is **Open orders**.
  Under them **Today's orders**,
  and **New order**: **Counter sale** and **Seat a table**. Closing the
  day is not here: it is under the profile, for someone with
  `shift.manage` (ADR-197).
- **History:** the order's events, oldest first, through `Timeline`: the time
  in the venue's zone, what happened and why, who did it, who approved it,
  and on which device. Read-only.

## Data

- `GET /api/v1/menu`, through `useMenu()`: kept for good, read again only
  when the stream names another menu version (ADR-069).
- `POST /api/v1/orders` on the first item of an order (the service type, and
  the table and guests if it has them), then `POST /api/v1/orders/{id}/lines`
  with the item's snapshot: name, price, choices, station, course, tax rate,
  HSN. Each tap has its own `Idempotency-Key`, reused by Retry.
- `GET /api/v1/orders/{id}`, key `["order", id]`. A command's answer replaces
  the cached order, so the rail redraws from the server's projection.
- The order in front is kept in `sessionStorage` (`mez.terminal.ticket`),
  each person's apart, and above the routes, so a reload or another screen
  comes back to it. After a lock (ET-11, ADR-573) the person who left it has
  it back; anyone else starts on their own ticket or a blank one and is told
  of the last one left, "Meera Iyer left order #0019 open." with **Open
  it**, the order staying open on the server, in Open orders and at its
  table.
- On a line: `.../lines/{line}/modifiers` `{from, to}`, `.../qty` `{from,
  to}`, `.../void` and `/comp` with the approval, and a remove, which is a
  void needing no manager (ADR-073). On the order: `.../notes`,
  `.../discounts`, `.../send`, a course's fire, `.../hold`, `.../resume`. All
  go through one ordered queue, one at a time.
- `GET /api/v1/orders`, key `["orders", "open"]`: the open orders and
  `late_after_minutes`, read again on any order event.
- `GET /api/v1/orders/{id}/events`: the history, with the names of every
  person and device the venue has had.
- `GET /api/v1/staff`: who can approve.
- WebSocket: an event for the order in front, or a resync, reads it again, so
  a line added on another device appears here.

## Interactions

| Action | Does | Emits | Then |
|---|---|---|---|
| Tap a category (the list or the strip) | Shows its items; empties the search | | Below `xl` the chosen one scrolls into view |
| Type in search | Finds items in every category whose name has a word starting with each word typed, ignoring case and accents; one word also finds a dish whose shortcode starts with it | | "Search results"; no category shows chosen |
| `/` on a keyboard, nothing focused | Puts the cursor in the search | | The empty field shows `/` where there is a pointer |
| Type a shortcode, with a quantity or not ("2 fc", "2fc", "2 x fc", "fc") | Shows that one dish, whatever the diet filter | | "Enter adds 2 × Filter coffee" over it, and what has run out after it, "· None left: Milk"; a dish sold out, "Filter coffee is sold out" (ADR-619) |
| Enter on a shortcode | Rings that many up, as a tap would (the dialog if a choice is open, at that quantity) | `line.added` | The field empties and keeps the cursor, for the next code. Sold out, by hand or by its stock: "Not added: Filter coffee is sold out." |
| Digits on a keyboard, nothing focused | How many the next dish rings up, 1 to 99; Backspace takes one off, Escape or its × drops it | | "3 ×  Tap a dish" in ink at the menu's foot, over the tiles |
| A tap (or Enter, or a hold) with a quantity typed | Rings up that many, or opens the dialog at that many | `line.added` | The quantity goes |
| Veg only | Toggles the Veg filter: veg and vegan dishes, never egg | | In ink while on |
| Diet, then a filter | Toggles it. Veg, Non-veg, Egg and Vegan add up (egg is in neither Veg nor Non-veg: a guest who eats it is Veg and Egg); Gluten free narrows what they leave | | The list stays open while they are tapped; Diet says what is on besides Veg |
| Tap a tile (Enter or Space on a keyboard) | Adds one with its default choices; the same dish again raises its line while the kitchen has not had it and its choices, course, note and discount are the same (ADR-574) | `order.opened` (first item), `line.added`, or `line.qty_changed` | The line appears faint, then settles, or its quantity goes up, and the rail scrolls to it; the tile's badge counts it. If the defaults leave a choice open ("Pick bread"), or one of them is sold out by its stock ("Pick milk", ADR-619), the dialog opens instead |
| Hold a tile 400 ms (right-click, or the menu key or Shift+F10) | Opens the item dialog, defaults chosen, for a choice, a quantity or a note | | Adds nothing until Add to order. A finger that drifts 10px is scrolling, not holding (ADR-430) |
| Tap a choice | One-of groups swap; an optional one-of clears on a second tap; a full group refuses another | | The button's price moves |
| Add to order | Adds the line with its choices, quantity and course, then its note | `line.added`, `note.added` | The modal closes |
| A quick note in the dialog | Toggles it in the line's note, in the venue's order before what is typed | | Pressed, with a tick |
| A course in the dialog | Chooses the course the new line waits for | | |
| Save changes | Sends what differs, in turn | `line.modified`, `line.qty_changed`, `note.added` | Closes. If only part was saved it closes and a toast says so |
| Tap a line | Opens it, closing any other; a second tap closes it | | Its tools under it |
| Stepper on an open line | Changes how many | `line.qty_changed` | |
| Note on an open line | Opens the line's sheet | | |
| % on an open line (from `xl`) | Opens Discount on the line | | |
| Bin on an open line | Before the kitchen has it, takes it off; after, opens Void | `line.voided` | Struck through, and off the total |
| Void or Comp, reason, approver, PIN | | `line.voided`, `line.comped` | Struck through, or marked |
| Discount, size, reason, approver, PIN | | `discount.applied` | A row under the line, or in the totals |
| Pick a table | Opens Tables | | Seating there puts the order in front |
| Dine-in, Takeaway, Delivery | Before the order opens, starts it as that | | Once open, the other two are dimmed and "Set when the order started." is written under them; on a `short:` screen the row gives way to the lines |
| "5 items · incl. GST" | Opens the subtotal and the tax rows under it, or folds them again | | |
| Print (the square) | Queues the bill on the receipt printer, another copy each tap; shut, "Printing the bill.", while one is out | `bill.printed` | A toast, "The bill is on its way to the printer."; the history says Bill printed. With no receipt printer: "Couldn't print the bill: There is no printer set up for this...", and nothing recorded |
| Send (its count is what waits) | Sends what waits, each station its own items, and fires the first course while none has gone | `ticket.sent`, `course.fired` | Shut, with no count, until something else waits |
| Fire course N | Fires the next course held back | `course.fired` | |
| Save for later (under "...") | Parks the order | `order.held` | A new order takes its place; this one is under Orders |
| Bill to a buyer (under "..."), a name, Bill to this buyer | Names who the bill is to | `buyer.set` | The sheet closes; the row reads Change the buyer |
| Change the buyer, Take the buyer off | Takes the buyer off the bill | `buyer.cleared` | The row reads Bill to a buyer |
| Resume | | `order.resumed` | The banner goes |
| Orders, then an order | Brings it to the front, off hold if it was saved | `order.resumed` if saved | Any sheet on the order left closes |
| Pay | Opens `/pay/:id` on this order | | `terminal-tender.md` |

**Taps to add a common dish: one**, on its tile. A dish whose choices must be
made takes three: the tile, the choice, Add to order.

## States

- **Loading:** "Loading the menu" where the cards go; the rail is there and
  empty.
- **Empty menu:** "No items on the menu yet. Add them in the back office." A
  category with nothing in it: "Nothing in this category yet."
- **No match:** "Nothing matches "latte"." with **Clear search**; "Nothing
  here matches the filters." with **Clear filters**.
- **Menu error:** "Can't reach the mez server to load the menu." with **Try
  again**. A menu already read keeps working while the server is away.
- **Empty order:** "No items yet" in the serif, "Tap a dish to start the
  order". The totals show zero.
- **Offline:** a tap still shows its line as Adding; when the command fails
  it becomes "Not added" with Retry, never a silent loss.
- **Sold out** (ADR-109): the tile stays in its place, hatched in stripes of
  its two grounds (its photo in grey), its name struck and its name and
  price in the quiet ink, the "Sold out" chip at the right of its price,
  and no count badge: it cannot be tapped or held. Never a fade: every word
  keeps full contrast (TECH-13, ADR-390). A screen reader hears "Latte, sold
  out". The clock is checked once a minute, so it comes back when the
  trading day turns. A dish sold out by its stock (ADR-618) reads the same;
  it comes back when stock is received or counted, the menu read again on
  the stream's word.
- **Run out** (ADR-618, ADR-619): a dish whose plain order uses stock the
  ledger says has none left (its own recipe, or a default choice's) says
  "None left: Bread slices" under its name, in mustard semibold, one line
  cut with an ellipsis (the label has every name), and still rings up: the
  ledger is not the shelf, and the cashier can look. The price keeps the
  tile's foot, so a row's prices line up. A tile that also asks for a pick
  because its default is sold out says both: "None left: Milk" and "Pick
  milk".
- **A line moved on while its modal is open:** saving is shut, with why:
  "This has gone to the kitchen. Void it and add it again."
- **Pay is shut:** "Nothing to pay yet.", "Resume this order to pay it.",
  "Wait for every item to be added." A paid order still open reads **Invoice
  and close** or **Close order** in place of Pay. An order with nothing on
  it (an empty table) owes nothing but is not paid: it reads **Pay**, shut
  (TILL-12).
- **A wrong approval PIN:** "That PIN isn't right. Try again." The PIN
  clears; the choices stay.
- **Permission denied:** a refusal shows on the line as its reason, or as a
  toast naming what was tried.

## Constraints

- The totals and the two buttons never scroll away.
- Every target is 48px or more: categories, Veg only, Diet and its filters,
  the tiles (96px), the service control, the bin, the stepper, the folded
  totals. Send and Pay are 56px. The stepper and the bin
  stand 8px apart. One target per tile: ADR-154's "+" is retired (ADR-430).
- No label is cut off at 1024: Pay's arrow comes only from `2xl`, and the
  head's details line holds "1:32 PM · 2 guests" on the 320px rail.
- Every number is tabular and right-aligned.
- Ink is the one commit, Pay, and says where you are (the category, a filter
  on, a dish's count). Green and red are the diet marks' alone here.
- A tile looks finished with no photo, and is never an empty icon.
- A tap is never lost to a slow server: the line shows at once, and taps go
  in order, so the order exists before its second item.
- Quantity and choices change only until the kitchen has the line (ADR-071,
  ADR-072); after that it is voided and added again.
- No negative choice prices: the orders domain refuses them (ADR-071).

## Reference

`mez Desktop POS.dc.html`, D03 POS Order (line 175) and D04 Item Modal (line
293). Left out, and why:

- **"Sort: Popular" and the list or grid switch** over the cards: nothing
  does either. Popular is a category instead.
- **Search in the top bar, with Ctrl + K:** the search is in the menu's head
  and takes `/` (Phase 19 Task 8, ADR-436), which a browser leaves alone. ADR-381's audit
  had moved it over the categories, when beside a serif title and four pills
  it took a row of its own (TILL-3); beside Veg only and Diet it fits the
  row at 1024 (ADR-430).
- **"Also ordered with"** in the modal: nothing records what sells together.
- **The modal's photo in an arch:** a plain block, and no block at all for an
  item with no photo (TILL-13).
- **Spice level** is not a section of its own: it is a group of choices if
  the menu has one.

Changed: the design's "Bestseller" pill reads **Popular**, the word the menu
uses, and is a category, not a crown on a tile (Phase 19, ADR-425). The
tiles follow T04 (`mez Terminal Selling.dc.html`), not D03's cards (ADR-430).
"Add Note" at the rail's head is the row under the lines only.
**Send to kitchen** on this screen is ours: the design draws it on Tables,
and a counter order has no other way to reach the kitchen (ADR-151).

Kept, though not drawn (rule 4): Orders, Order history, Discount the order,
Fire course and Past bills under "..."; the line's sheet, with Comp and Void;
the approval by a second person's PIN.
