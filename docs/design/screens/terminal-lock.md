# Terminal: Staff login, and pairing

The sign-in screen everyone starts a shift on, and before it the pairing
screen a device sees once. Rebuilt from D01 in the rebuild's Task 2 (ADR-148).
The same two screens serve the back office: `web/shared/screens/LockScreen.tsx`
with `login/ProfileTiles.tsx` and `LoginPad.tsx` (the brand panel went in Phase 19 Task 21a), and
`PairScreen.tsx`.

## Purpose

Get the right person onto this device in one tap and four digits, tell them
plainly when that cannot happen, and send them on to their own work.

## Layout

**Staff login** (T02; Phase 19 Task 21a, ADR-496), two columns from 1024px
wide and one under it, on the canvas; nothing scrolls at 1024x768,
1366x768 or 1920x1080. No brand panel, slogan, script line or arch: a
screen staff use forty times a day carries the mark, the venue's name, the
profiles and the pad, and nothing else.

- **Left, the rest of the width:**
  - Along the top, the mark and the connection indicator.
  - The venue's name and the day, from the venue's clock ("Corner Cafe ·
    Sat 7 Nov"; between midnight and the day start, the trading day still
    running), over **Who's signing in?** at the title's size and weight.
    The same question on the till, a waiter's tablet and the back office.
  - A notice, when the last session ended on its own.
  - **The profiles** (`ProfileTiles`): a card for each person, their
    initials in a round, their name and their role under it, in two rows,
    as many to a page as two rows hold (`profilesPerPage`, tested; never a
    fixed count, ADR-255). A row is measured and counted in cards, More and
    Back a card each. Everyone shows when everyone fits; otherwise a page
    keeps one card for More or Back over two pages, two over more. The
    chosen one has the ink ring inside its edge and its initials filled in
    ink. **More** goes to the next page, round to the first; on the second
    of two pages only **Back** shows. Under 640px the cards are two across,
    each half the row, and a row of two pages over four rows, so a team of
    five is on one page on a phone (BO-35); a row of fewer than two cards
    shows four to a page and wraps. Picking a profile where the pad is under
    them (a phone, an upright tablet) brings the pad into view; beside them
    nothing moves.
- **Right, a panel a rail wide** (`w-rail`: 320 at 1024, 355 at 1366, 400
  at 1920), on the raised ground with a hairline; under 1024 it is under
  the profiles:
  - The venue's time at the top right.
  - **The pad** (`LoginPad`): the chosen person's initials in an ink round
    over their name and "Enter your PIN" ("Choose your profile" and "Then
    enter your PIN here" before anyone is, the round sunken and empty, so
    nothing moves), the PIN's dots, then a 3 by 4 grid of keys: 1 to 9,
    delete, 0, and **Login** in ink with its arrow as the twelfth key. The
    keys are live before a name is chosen: one pressed says "Tap your name
    first." on the error line (TILL-22, ADR-381, ADR-393).
  - The error line, always reserved, under the pad.
  - "Forgot your PIN? A manager resets it in the back office, under Staff."
    at the foot.

Under 820px high (`short:`) the padding, the space above the profiles,
the cards' padding and the pad's round step down; no text changes size.
The server's version is not on this screen: the till's foot and the back
office's Settings say it.

**Pair, on an Android tablet's browser** (ADR-748): where the page was
opened by a pairing code's QR, for a till or a kitchen display, and the PC
carries the mez app, the code is not tried. The left side says "You
scanned a pairing code. On an Android tablet there are two ways to use it:
the mez app, or this browser." and the form's place holds a card, **Get
the mez app for this tablet**: that the code is not used up, three
numbered steps (download it though the browser warns, open it and allow
installs from this browser, open mez and scan the same code again),
**Download the mez app** (the primary, `/app/mez.apk`) and **Use this
browser instead**, which tries the code as below. Opened by its address
with no code, the form below with one line under its button: "On an
Android tablet the mez app is the better way: download it, install it, and
pair from the app." The app itself, any other system and a back office see
none of this (`tablet-app.ts`).

**Pair** (T01): the mark and the server along the top; then, side by side
from 1024 wide, **Pair this terminal** (back office, kitchen display) with
"It needs a code from the back office, once." and three numbered steps in
the back office's own words ("In the back office, open Devices.", "Choose
Pair a device, pick what this device is, and Make a code.", "Type its eight
characters here. A code works once, for 10 minutes."). At the venue's own
computer, where the venue is made and no device has ever paired with it
(`unpaired`, told to this computer alone; SET-41, ADR-729), there is no
back office anyone can open, so the lead says so ("The venue is made, and
nothing is paired with it yet, so there is no back office to make a code
in. This computer pairs itself.") and the steps are the shortcut's: "Open
mez from its shortcut on this computer's desktop.", "Windows asks whether
mez may make changes: choose Yes. mez pairs this computer and opens the
till.", "Sign in as the venue's owner, with the PIN chosen in setting up.
Or run mez pair on this computer and type its code here."
(`pair-words.ts`). On a Mac (`system`, told to this computer alone;
ADR-738), whose mez.app pairs nothing (ADR-735, 6), the lead ends "This
Mac makes its own code." and the steps are Terminal's: "Open Terminal on
this Mac: it is in Applications, in Utilities.", "Run sudo -u _mez
/Applications/mez.app/Contents/MacOS/mez pair and give your password when
it asks. It prints a code.", "Type the code here, then sign in as the
venue's owner, with the PIN chosen in setting up." In a container
(`container`, ADR-739), at its computer only where it shares that
computer's network, the lead ends "mez makes one in its container." and
the steps say to open a terminal in the folder with mez's compose file
and run `docker compose exec mez /mez pair`. Before the venue is made, a
device that is not at the computer is told where setting up is done in
place of all this; in a container that is how to get the setup link:
`docker compose exec mez /mez setup-link` on the computer Docker runs on,
the link it prints opened in a browser there, then this device paired
with a code from it (`PairScreen.tsx`, ADR-739). Then a card with a
notice if the device was just unpaired, the code field in Geist (20px,
letter-spaced, `XXXX-XXXX`), "Letters and numbers. O is read as 0, and I or
L as 1." (the server reads them so, `id.Normalize`), the error line, and
**Pair** in ink at the charge size.

## Data

- `GET /api/v1/devices/me` at start, through `AuthStore.boot()`: is the
  stored device still paired? Refused sends the device to Pair with a reason.
- `GET /api/v1/staff`, key `["staff"]`: the profiles, with each person's
  role. Read afresh every time the screen shows (ADR-115).
- `GET /api/v1/venue`: the venue's name and time zone, for the foot.
  `GET /api/v1/version`: the version (a paired device's to read, ADR-703).
- `POST /api/v1/sessions` `{ staff_id, pin }`: sign in. The session token goes
  to `sessionStorage`, the device token to `localStorage`, both under
  `mez.<app>.*` (`web/shared/auth/storage.ts`).
- `POST /api/v1/devices/pair` `{ code }`: pairing.
- `DELETE /api/v1/sessions/current`: Lock, from the profile menu.
- WebSocket: none of its own. The indicator reflects the app's stream, and a
  stream refused as unpaired sends the screen to Pair.

## Interactions

| Action | Does | Then |
|---|---|---|
| Tap a profile | Chooses it, clears the PIN | The pad is enabled and names them. With one person on the list they are chosen already |
| More, Back | Shows the next page, or the one before | Whoever is chosen stays chosen; the pad still names them |
| Tap a digit, or type one | Appends, up to 8 | A dot fills; past four, a dot is added |
| Delete, or Backspace | Removes one digit | |
| Login, or Enter | `POST /sessions` once the PIN has 4 digits | Signed in: the Gate goes to `/`, which lands the person by their role (`terminal-shell.md`); the order left in front is theirs again, or named to them as another's (ADR-573) |
| Wrong PIN | | "That PIN isn't right. Try again." The PIN is cleared |
| Locked out (429) | | "Too many wrong PINs. Try again in 14:41." counting down from `Retry-After`; the pad and Login wait until it ends |
| Server unreachable | | "Can't reach the mez server at host. Check this device is on the venue's network. Your PIN wasn't checked." |
| Pair | `POST /devices/pair` once the code is whole | Paired: the Gate goes to Staff login |

Enter signs in from anywhere on the screen, except on a focused button or
link, where it is that control's own click: a profile is chosen, More pages.

## States

- **Loading:** a splash (the logo and "Checking this device") until the stored
  device is confirmed, so no screen renders on a guess; then "Loading staff…"
  where the profiles go.
- **Empty:** "Nobody can sign in here yet. Add staff in the back office."
- **Error:** the staff list failing says where the server should be, with
  **Try again**. Each sign-in error is one line in the reserved space, so
  nothing under it moves.
- **Offline:** if the server is unreachable at start, the stored device and
  session are trusted and the indicator says what is wrong, with **Retry
  now**. A device that boots before its server must not have to pair again.
- **Session expired:** "Your session ended. Sign in again to carry on."
- **Someone removed while chosen:** they stop being chosen and what was typed
  goes.
- **Unpaired:** Pair, with "This device was unpaired from the back office" or
  "The server no longer recognises this device".
- **A code for another app:** "That code pairs a kitchen display, and this is
  the terminal. Ask for a terminal code."
- **Permission denied:** not on this screen; anyone on the list may sign in.

## Constraints

- Keys are 76px on a tall screen and shrink with its height,
  `clamp(48px, 7vh, 76px)`: never under the 48px a thumb needs (ADR-014). The
  spacing above the profiles and the pad tightens under 900px and again
  under 820px high.
- A row of profiles that changes width (a window resized, a tablet turned)
  pages again, keeping whoever is chosen in view.
- A physical keyboard types into the PIN from anywhere on the screen.
- The error line is always reserved (`min-h-6`), so an error never moves
  Login out from under a finger.
- Nothing tells an onlooker more than the dots already do. A wrong PIN and an
  unknown person read the same (ADR-056).
- The role under a name is the role's name as the owner wrote it; it decides
  nothing here.

## Reference

`docs/design/reference/mez/mez Desktop POS.dc.html`, D01 Login (line 36).
Departures:

- **The dots grow from four.** The design has four fixed boxes; PINs are 4 to
  8 digits (ADR-056), so Login is a key and Enter, not an auto-submit on the
  fourth digit.
- **Initials, not photographs.** Nobody has a photo yet.
- **No illustration.** The design's chef at the pass and the dark script card
  beside it are placeholders for artwork that does not exist.
- **Login is the twelfth key**, where the design has Clear: delete is enough
  for eight digits. T02 signs in on the fourth digit; with PINs of 4 to 8
  (ADR-056) Login is pressed.
- **A connection indicator in the foot.** The design has none here, but a PIN
  refused by a server that is not there reads as a wrong PIN otherwise.
- **Pair was ours** until T01 drew it, which Phase 19 Task 21a follows but
  for its six boxes: the code is eight characters in one field. While the venue is not made
  (`GET /api/v1/setup` says `needed`) Pair has no code field: the terminal
  on the server's own machine goes to the wizard (`setup-wizard.md`), the
  back office there links to it, and any other device is told to go to that
  computer, with Check again.

**The second language** (`new-claude-design/mez Terminal Floor and Shift.dc.html`,
T01 and T02; Phase 19 Task 21a, ADR-496). Taken: no brand panel, one
question, the profiles as cards in two rows, the pad in its own panel with
the chosen person over the dots, the time over the pad; Pair as one
question with where the code comes from, and the form on a card. Not
taken: "Signed in today" on a card (the list says nothing of who signed in
today), the line on who opened the shift and with what float (a screen
anyone can read says nothing of the drawer), signing in on the fourth
digit (above), the till's name beside the connection (the device's name is
not the sign-in's to say), and "Who's on the till?" (the same screen signs
in a waiter's tablet and the back office).
