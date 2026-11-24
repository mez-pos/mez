# Guest: a dish, opened

One dish with the choices it comes with. Built in phase 11 Task 3c
(ADR-208). `web/guest/src/ItemSheet.tsx`, on the rules in
`web/shared/modifier-selection.ts`, which are the till's. A sheet over the
menu (`guest-menu.md`); it has no path of its own.

## Purpose

Let a guest make a dish theirs, see what that costs, and add it.

## Layout

A sheet: from the bottom on a phone, at most 85% of the height, the menu
dimmed behind it. Its ground runs under a phone's home bar, and its foot
sits above it (GST-6).

- **The head:** the dish's name in the title's weight, and a close control.
- **The body,** which scrolls:
  - its photo, 4 by 3, when it has one;
  - its price at 20px in the title's weight;
  - its description, in full;
  - quiet tags (sunken, 8px corners), each only when true:
    **Vegetarian**, **Vegan**, **Contains egg** or **Non-vegetarian**;
    **Gluten free**;
    **Popular**. The diet mark on the menu's card is the coloured one;
  - **each group of choices,** in the dish's order: its name in semibold,
    and at the right, in a tag, what it asks for ("Required", "Optional",
    "Select multiple", "Up to 2", "Required · Choose 2 to 3"), mustard
    while a required group is still unmet, as the till's is: it asks, and
    nothing has failed, so never red. Under it one row for each choice: a
    round mark for a choose-one group and a square one for choose-several,
    the choice's name, and what it adds ("+₹40.00"), takes off ("−₹10.00")
    or nothing when it costs the same. A chosen row is the till's (an ink
    edge on the selected ground, its name in semibold, the mark in ink).
    An allergy, by its kind, has the warning glyph and its words in red
    semibold, chosen or not, with "Allergy:" before a name that does not
    say it, and its name wraps whole; chosen, its row is the danger tint
    with a red edge. A removal reads as any choice: the guest's own words
    (EG-5, ADR-583);
  - **A note for the kitchen (optional),** one line under the choices,
    "Less spicy, no onions" in it until something is typed (EG-2,
    ADR-600). It holds what the kitchen's printer prints: a character it
    cannot ("no 🥜") is said under it, "The kitchen's printer cannot print
    “🥜”. Use letters, numbers and punctuation.", and the button reads
    "Change the note" and is off; over 140 characters, "Keep the note to
    140 characters.". Not on a dish sold out, nor where the table takes no
    orders.
- **The foot,** which stays: how many (1 to 20), and **Add · ₹200.00**,
  the primary button, with the figure for the dish, its choices and the
  count. One line beside the count on a 360 phone, at twelve of a dish
  too ("Add · ₹2,280.00"); a group with a long name, on a button that says
  what is missing, ends in an ellipsis rather than push the count off the
  screen (GST-12).

## Data

The dish and its groups, from the menu already read. Each group starts on
its defaults. Nothing is sent.

## Interactions

| Action | Does | Then |
|---|---|---|
| A choice in a choose-one group | Swaps to it | Tapping the chosen one clears it only if the group is optional |
| A choice in a choose-several group | Adds or removes it | When the group is full the others are dimmed until one is let go |
| − and + | Changes how many | The button's figure follows |
| Add | Adds the line to the cart and closes | Onto the line with the same dish, choices and note, if the cart has one; another note is another line |
| Close, the scrim, Escape | Closes | Nothing is added. Once a choice or the count is changed from where the sheet opened, or a note is written, the scrim no longer closes it (GST-31, ADR-387's held form, ADR-513): a stray tap above it loses nothing. Close and Escape still do |

## States

- **A required group unmet:** the button is disabled and says what is
  missing: "Choose size".
- **Sold out,** including a dish that sells out while its sheet is open:
  no choices, no count, and "Sold out for now" where the button was. A dish
  sold out by its stock (ADR-618) is the same `sold_out`.
- **A choice sold out by its stock** (ADR-618, ADR-619): its row stays in
  its place on the sunken ground, its name struck, "Sold out" in the
  warning chip's colours where its price was, never a fade (TECH-13); a tap
  takes nothing, and a default that is sold out starts unchosen, so a
  required group asks ("Choose milk"). What ran out is the kitchen's
  business: the phone never names the stock.

## Constraints

- A guest can build nothing a cashier could not: the same rules, the same
  file.
- Every row is 48px at least and is a radio or a checkbox to a screen
  reader, whatever it looks like.
- The figure on the button is for showing. The server prices the order
  (Task 4).
- No drag to dismiss: a drag is never the only way to do something.

## Reference

`docs/design/reference/mez/mez Mobile Customer.dc.html`, M03 (lines 142 to
190).

**Left out:**
- "Chef's Special", the star rating and the script line over the photo:
  the menu records none of them.
- The cart icon on the button, and the drag handle.

**Changed:**
- Choices are full-width rows, one under another, where the design sets
  sizes three across and extras two across: a row holds a long name and a
  price at 48px, and a third of a phone's width does not.
- "Bestseller" is **Popular**, the menu's own word, and sits with the
  other pills.
- Prices in full, as on the menu.
- "Add to order" is **"Add"**, as on the card (GST-12, GST-13, ADR-396):
  it puts the dish in the cart and sends nothing, and "Add to order" read
  as sending. "Add to cart · ₹2,280.00" does not fit beside the count at
  360.

**Kept that the design does not draw:** the button naming the unmet
group, the dimmed rows of a full group, and the sold-out state.

**The second language** (`new-claude-design/mez Guest Ordering.dc.html`,
G3; Phase 19 Task 20a, ADR-491). Taken: no serif, what a group asks for
in a tag, "Add · ₹230" beside the count (it fits at 360 with twelve of a
dish: "Add · ₹2,280.00"). Kept against it: the price under the name, not
beside it in the head (the sheet's head is the kit's); rows in their own
edges, where G3 draws them on hairlines, so a chosen one shows as the
till's does; prices with their paise; and the group's words from the
till's rules ("Required", where G3 says "Pick 1").
