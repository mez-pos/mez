# Guest: the cart

What the guest has chosen and what it comes to. Built in phase 11 Task 3c
(ADR-208). `web/guest/src/`: `Cart.tsx`, `cart-logic.ts`, `use-cart.ts`,
`Notice.tsx`. The hash `#cart` on a table's path. It is the phone's own
list until **Place order**, which Task 4c added (ADR-213, `guest-order.md`).

## Purpose

Let a guest see their order before it is one: every dish, the choices on
each, how many, and the total.

## Layout

- **The bar,** stuck to the top: back to the menu, "Your cart" at 20px in
  the title's weight, the count in a sunken tag ("3 items"), and **Clear**
  at the right, 48px like everything else a guest taps (GST-7). While Clear
  asks ("Tap again to clear") the count steps aside, so the question fits a
  360 phone. The count and Clear are left out of an empty cart.
- **A notice,** when a dish was taken out (see States).
- **The lines, in one card** on hairlines (G4; Phase 19 Task 20b,
  ADR-492). Each: the diet mark and the dish's name in semibold; its
  choices in words under it ("Large, Regular sugar"); an allergy not among
  them but under them, in a chip of the danger tint with the warning glyph
  and its words in bold, "Nut allergy", "Allergy: Peanuts" (EG-5,
  ADR-583); the guest's note on it, "Note: No onions" (ADR-600); the
  line's total, and
  beside it "· ₹100.00 each" when there is more than one; and the count with
  − and + at the right.
- **Add more dishes,** the card's last row, with a plus, back to the menu.
- **A note for the order (optional),** one line under the card, "It's a
  birthday, all at once" in it until something is typed (EG-2, ADR-600):
  held to what the kitchen's printer prints, as the dish's note is, and
  Place order reads "Change the note to order" and is off while it cannot
  be taken. Shut while the order is being placed.
- **The total,** a card. Where the prices hold the tax or the venue
  charges none: "Total (3 items)", the figure at the title's size and
  weight, and "Prices include any taxes." (GST-2, ADR-386). Where the bill
  adds tax (the landing's `tax_added`), the venue's own rows, as the
  bill's summary has them (EG-3, ADR-599): "Items (3)", "Discount on the
  bill" with a minus where the table's bill has one, "Tax", a hairline,
  and "Total" at the title's size; under it "What this order adds to the
  table's bill, with tax." (to collect: "What you pay for this order,
  with tax."). They add up to the paisa. While the venue works it out the
  tax and the total are dots in rows that do not move, the line under
  them says "Working out the tax.", and the card is `aria-busy`. Where it
  cannot be had (no answer, a dish refused), the card is the dishes and
  "Before tax, which is added on the bill.", as before ADR-599, which
  never promises less than the bill. A screen reader is told each change
  with its labels, from a status kept in place under the card ("Tax
  ₹14.00. Total ₹294.00, with tax.").
- "An allergy? Please tell a member of staff as well.": a note reaches the
  kitchen, and a person can say what is in a dish.
- **Why it was not placed,** when it was not, in the danger tint; for the
  venue not reached, gone once it answers again (ADR-668).
- **At most twenty:** a line at 20, where + stops, says "20 of one dish at
  most." under it, as the dish's sheet does under its count (EG-8, ADR-668).
- **Place order · ₹530.00**, the primary button, 58px, full width, with
  the card's total: where tax is added, the total with it; while the venue
  is still working it out, no figure, and off. While it
  is being sent it reads "Placing your order" and is off, Clear is hidden,
  and the steppers, **Add more dishes** and Back are shut, dimmed with the
  counts still shown: what is shown is what goes (GST-26, ADR-510). Once
  placed, the order takes the cart's place in the phone's history, so Back
  from it is the menu, not the cart it emptied (EG-8, ADR-667). The
  page's end keeps at least a phone's home-bar inset clear (GST-6). Where
  the table takes no orders now (GST-16, ADR-513), over it the note the
  landing has, and it is off; the cart keeps what is in it, and an
  earlier refusal gives way to the note and is let go, so it does not come
  back when the table opens (GST-42, ADR-515). The table's
  answer is read again when the phone comes back to the page and when an
  order is refused for it (`no_open_shift`, `table_not_ordering`), so a
  venue that closed while a cart was built is told here.
- **The strip** over the screen while the phone remembers an order placed
  (`guest-order.md`), sticking with the head (GST-4): the newest, and what
  an earlier one needs the guest to see (GST-25).

## Data

- The cart is on the phone, in `localStorage` under `mez.cart.<code>`: for
  each line the dish's id, the chosen choices' ids, a count and its note.
  No names and no prices. The order's note is beside it, under
  `mez.cartnote.<code>`, and goes with Clear, with the cart emptied a dish
  at a time, and with the order placed.
- Two tabs of one phone on the same table (the code scanned twice) are one
  cart (Phase 20 Task 44, ADR-666): each takes up what the other leaves in
  `localStorage`, the cart and its note, so a dish added in one shows in the
  other, and an order placed in one empties the cart in the other. A tab
  left open cannot place the same dishes twice.
- Place order sends each line's `note` and the order's `note`, where there
  is one (ADR-600); a note refused by the venue (`note_invalid`) is said in
  its words. The price is asked without them.
- Names and prices are read from the menu each time it is shown, so a
  price that changed while the phone was in a pocket is never shown as it
  was.
- Where the bill adds tax, the cart's ids and counts are sent to
  `POST /order/api/t/{code}/quote` (`/p/` to collect) once the cart has
  been still for 300 ms while it is shown, and the venue answers
  `dishes`, `discount`, `tax` and `total`: the cart priced on the table's
  open bill by the projection that will bill it, the figure a round paid
  first is asked (ADR-225). The bill is read only for a phone whose
  session is bound to it, or where guests pay first; a phone with no
  session has the cart priced as a bill of its own (ADR-262). Nothing is placed; it has a limit of its own,
  apart from the table's reads and its thirty changes a minute. Never
  from a cache: the question is the ids, the counts and the menu's sum
  for them, and a cart that comes back to what it was is asked again. An
  answer whose dishes are not the phone's own sum, or whose rows do not
  add up, is not shown: the card says "before tax" and the menu is read
  again; a refused dish reads the menu again too, and the cart takes it
  out and says so. A bill on hold or being settled refuses the price as
  it would the order (`table_not_ordering`): the table is read again and
  the cart shows its note.
- Where storage is refused (a private window) the cart lasts as long as
  the page.

## Interactions

| Action | Does | Then |
|---|---|---|
| + | One more, up to 20 | The line and the total follow |
| − | One fewer | At none the line is taken out: it is the way to remove a dish |
| Clear | Arms: the button reads "Tap again to clear" for four seconds, and the count steps aside for it | A second tap empties the cart |
| Add more dishes, Back | The menu | The cart's bar is at its foot |
| OK on a notice | Dismisses it | |
| Place order | Sends the cart as ids and counts | The orders placed, and what the order took is out of the cart; refused, the cart stays and says why |

The same dish with the same choices and note is one line, however many
times it is added; with other choices, or another note, it is another.

## States

- **Empty** (M11a): "Your cart is empty. Add something delicious and it'll
  show up right here.", **Browse the menu**, and **See the table's bill**
  (`guest-bill.md`) where the menu and the landing offer it, once this
  phone has a bill to read (GST-41, ADR-515).
- **A dish can no longer be ordered:** each time the menu is read the cart
  is held against it. A line is taken out when its dish is gone or sold
  out, a choice it was made with is gone or sold out by its stock (ADR-619),
  or its choices no longer satisfy
  a group. The guest is told, on the menu and on the cart, in a notice
  that stays until dismissed: "Chocolate brownie is no longer available
  and was taken out of your cart."

## Constraints

- **The figure on Place order is the card's**: the venue's total where
  tax is added, the menu's arithmetic where it is not. The order's screen
  after it shows the round as the venue took it, the dishes before tax
  (`KNOWN.md`).
- What the order took leaves the cart only once the venue has it, and
  nothing else does: a dish added from the menu while it was being placed
  (by the phone's own Back, which the page cannot shut) stays, to be placed
  next (GST-26, ADR-510).
- Money is integer minor units from the menu to the total, never a float.
- What is in storage is not trusted: anything that is not a line is left
  out, a count is held to 20 and a cart to 50 lines, and a note the
  kitchen could not take is dropped, its line kept.
- The guest's menu carries no tax rates and the phone works out no tax:
  the venue does, through its tax profile, and the cart shows its answer
  (ADR-599). Whether the bill adds tax is the venue's `tax_added`.
- A notice does not fade. A toast that fades is how someone finds out at
  the counter.

## Reference

`docs/design/reference/mez/mez Mobile Customer.dc.html`, M04 (lines 194 to
250) and M11a (line 524).

**Left out, for 4d and after:**
- "Your order is secure", the tip, and paying at the table or the counter.
- CGST and SGST in the summary: the cart's tax is one row, "Tax"; the
  bill names each.
- The photo thumbnail on each line, and M11a's chef illustration.

**Changed:**
- Where tax is in the prices the summary is one figure and a sentence
  about tax, where the design itemises a bill.
- Clear is asked twice, on the button itself. The design asks nothing.
- "Place Order" is "Place order": buttons are in sentence case (GST-13).
- − at one removes the line; the design draws no way to remove a dish.

**Kept that the design does not draw:** the notice for a dish that can no
longer be ordered, and "each" under a line of more than one.

**The second language** (`new-claude-design/mez Guest Ordering.dc.html`,
G4; Phase 19 Task 20b, ADR-492). Taken: the lines in one card with the
count at the right, the way back to the menu inside it, the total at the
title's size. Kept against it: **"Your cart"**, where G4 says "Your
order" (once an order is placed the strip over this screen says "Your
order: Being made", and one name for two things is none); **"Place order
· ₹840.00"**, where G4 says "Send to the staff" over "They check it and
send it to the kitchen." (false for a phone whose order was accepted
already, which goes straight to the kitchen, at a venue where guests pay
first, and for an order to collect; the cart cannot tell which it is);
"Prices include any taxes.", where G4 says "Prices include GST" (the
guest is not told the venue's tax); and the diet marks. Taken since: "Add
a note for the kitchen", as a note on the order (ADR-600). Not taken:
"Nothing
is charged now: you pay at the end, here or at the counter" (false where
guests pay first).
