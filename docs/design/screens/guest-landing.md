# Guest: the landing, and when the venue cannot be shown

Where the code on a table leads. Built in phase 11 Task 3b (ADR-207).
`web/guest/src/`: `App.tsx`, `Landing.tsx`, `Problem.tsx`, `route.ts`,
`use-guest.ts`. Path `/order/t/<code>` on the venue's wifi, `/t/<code>` or
the same `/order/t/<code>` through the relay. No device and no sign-in.

## Purpose

Tell a guest who has just scanned a sticker that it worked: which table they
are at, and whose. Then one thing to do.

## Layout

One column, at most a phone and a half wide, on the canvas, set to the
left (G1; Phase 19 Task 20a, ADR-491).

- **The venue's name**, the page's heading, at the title's size and
  weight. It is where mez's logo was: the guest is at the venue's table,
  not mez's (GST-10).
- **The table** under it in a tag, sunken and without an edge as on the
  menu's bar, so it is never taken for a button: "You're at Table T4" (a
  table already named "Window table" is left as it is), or "Order to
  collect".
- **What happens, in three numbered steps** (`landingSteps`, tested), said
  once before the menu, each only what holds at every venue. At a table:
  "Pick what you'd like from the menu.", "The staff check your first
  order, then the kitchen makes it." (a phone's later orders go straight
  through, `guest-order.md`), and "See the bill here any time, and pay
  when you're ready." (the landing does not know whether the venue takes
  payment online, so it promises the bill, not a way to pay). To collect:
  the same first step, "Pay for it here, on this phone.", and "We call
  your code at the counter when it's ready.". The numbers sit in sunken
  rounds: ink fills only what is chosen. Not while the table takes no
  orders: the note below takes their place, since they promise an order
  checked by staff that this phone cannot place (GST-40, ADR-515).
- **Start ordering**, the primary button, full width, at the foot of the
  screen where a thumb is, at least a home bar's inset clear of the edge
  (GST-6). Where the table takes no orders now (the table's answer says
  `ordering` false, GST-16, ADR-513), a note in the warning tone says
  why, where the steps were (ADR-515), and it reads **See the menu**:
  "Ordering is closed right now.
  You can look at the menu, and order from a member of staff." with no
  shift open, or "This table's bill is being settled, so it cannot take
  another order. Ask a member of staff." The answer is read again every
  30 seconds while it is so, and the screen opens by itself.
- **See the table's bill**, a secondary button under it, once this phone
  has a bill to read (`has_bill`, or an order of the visit sent onto one;
  GST-19, ADR-513); the primary over See the menu where the table's bill
  is being settled, which is what a guest then came for.
- Whether the table takes orders is the phone's own answer (ADR-513): a
  bill paid in full takes the sitting's next order onto a new bill, so a
  phone of the sitting orders, and another phone at the same table is
  told the bill is being settled. On a screen wider than the column (768 and up: a tablet, a
  laptop) the whole stands in the middle and the button sits under the
  steps, not far below them (GST-14).
- **"Ordering by mez"** under the button, small and muted, with the logo at
  16px: the software, said once (GST-10).
- **The tab's title** is the venue's name, once the table is known.

## Data

- `GET /order/api/t/{code}`, key `["guest", "table", code]`: the venue's name
  and currency and the table's name.
- **The phone's session for the sitting** (ADR-262). While the table has no
  ticket open, the landing also answers `session`, a `gst_...` token, unless
  the phone sent one that is still good. The phone keeps it by code
  (`mez.session.<code>`, shape-checked, `session-logic.ts`) and sends it as
  `X-Guest-Session` on every call under the code. At a table with a ticket
  open it gets none: the code alone does not make a phone one of the party,
  and its first order asks staff to let it join (`guest-order.md`). The
  landing and the menu never need a session.
- The menu is asked for as soon as the table is known, so it is there by the
  time the guest taps (`guest-menu.md`).
- The code is the last segment of the path after `/t/`; the screen is the
  hash: none for the landing, `#menu` for the menu. There is no router.

## Interactions

| Action | Does | Then |
|---|---|---|
| Start ordering, or See the menu | Sets the hash to `#menu` | The menu, from the top |
| See the table's bill | Sets the hash to `#bill` | The bill (`guest-bill.md`) |
| The phone's Back, on the menu | Clears the hash | This screen |

## States

- **Finding the table:** "Finding your table", centred.
- **The code leads nowhere** (404 `table_code_unknown`, or a path with no
  code in it): "This code does not lead to a table. Scan the code on your
  table again, or ask a member of staff." No button: a code is wrong until
  it is scanned again.
- **The venue cannot be reached** (no network, a timeout, the relay's 502,
  503 or 504, or a 429): "Can't reach the venue. Check your connection and
  try again. You can always order at the counter." and **Try again**.
- **Anything else:** "Something went wrong. Try again in a moment, or order
  at the counter." and **Try again**.

## Constraints

- Every screen that says something failed names the counter. Nobody leaves
  hungry because a phone could not reach a kitchen.
- One primary button. No claim is made for the venue: a line like "A small
  place for big moments" is the venue's to say, and it has nowhere to say it
  yet (GST-10).
- The whole guest app is under 60 KB gzipped (`make build-web` fails over
  it), and the server sends it gzipped to a phone that asks, so that is
  what crosses the network (GST-28, ADR-512): no router, no icon pack, nothing from `shared/ui`'s index, only the
  files it uses.
- Fonts are `font-display: swap`: the text is there before the faces are.
  The guest loads Geist alone (`shared/fonts/guest.css`), 18 KB, preloaded
  by `index.html`; no Geist Mono and no Indic face. It counts against its
  own budget, 72 KB, and the build fails over it (GST-11, TECH-18,
  ADR-397, ADR-425).

## Reference

`docs/design/reference/mez/mez Mobile Customer.dc.html`, M01 (lines 36 to
66), and for the states M11d and M11e (lines 560 to 580).

**Left out:**
- The language switch. There is one language.
- The arch-cropped hero photograph. A venue has no hero photograph to show.
- The three claims at the foot (Easy Ordering, Freshly Made, Better Dining).
  They are the venue's to make, not the software's. So are the small-caps
  "Good food brings people together" and the script "A small place for big
  moments ♡", which every venue showed until GST-10 (ADR-397).
- M11d's "Rescan QR" button and "your cart is saved": a page cannot open the
  camera on the sticker, and there is no cart yet.
- M11e's "ask Rohan" and the bell: no call-waiter until M07 is built.

**Changed:**
- "Welcome!" is "Welcome to <venue>": the design shows only mez's name, and a
  guest should see whose table they are at. The venue's name stands where
  the logo was drawn; mez is a line at the foot (GST-10, ADR-397).
- "Scan. Order. Relax." was "The whole menu, at your table." until Phase
  19, and is G1's three steps since. The button was "See the menu" until
  a guest could order (Task 4c), and is the design's "Start ordering"
  since, in sentence case like every button (GST-13).
- M11d's "Session ended" is "This code does not lead to a table": that is
  what happened. A session that has ended (ADR-262) is never a screen: the
  app drops it and reads the landing again, which hands out another where it
  can.

**Kept that the design does not draw:** the "Finding your table" state, and
the plain "Something went wrong".

**The second language** (`new-claude-design/mez Guest Ordering.dc.html`,
G1; Phase 19 Task 20a, ADR-491). Taken: the venue leading, the table as a
tag, the three steps, one Start ordering. Left out: the venue's photo, its
initials in a square and "Indiranagar · open until 11 PM" (the venue
records no photo, area or hours for a guest); the icon in the table's
tag; and the steps' words where they would not hold at every venue (G1's
"The staff check it" for every order, and "here or at the counter" for
paying).
