# mez hand walk: the lab guide

You are testing **mez**, an open-source, self-hosted point of sale for cafes
and small restaurants: a Go server on SQLite and three React apps (the till,
or "terminal"; the kitchen display; the back office), plus a small guest app
a phone opens from a table's code. Someone needs to know, honestly, whether
the part you are given works for a real cafe: every bug, every gap, every
place the screen gets in a cashier's way. Your brief says which part, which
lab, and how many tool calls you have.

The source is the repository this guide is in. **Read it when it helps you
understand or confirm a bug; never change it**: no edits, no `make`, no `go
build`, no `git` that writes, nothing written under it. Your own files go in
your lab's folder.

## Your lab

A lab is a copy of a test venue running on its own port, with its own
stand-in printers and its own headless browsers, already paired as the
venue's devices (`build/dev/sim/lab.mjs` made it, ADR-543). The venue is
**Saffron Lane Cafe**, Bengaluru: GST added on top of the price, rupees.

```
<lab>/
  lab.json      its port, its printers' addresses, its devices and their sizes
  state.json    device tokens, staff ids and PINs, table ids and guest codes, menu ids
  clock.txt     the venue's clock: seconds ahead of the PC's
  client.mjs    the simulation's API client, pointed at this lab (below)
  venue/        the venue's data folder (mez.db)
  shots/        your screenshots
  prints/       what the venue printed: prints/<printer>/<n>.txt (decoded) and .bin, prints/index.log
  logs/         server.log (JSON, large: grep it, never print it whole), keeper.log, chrome-<device>.log
```

Run everything from the repository's root with your lab named:

```sh
export MEZ_LAB=<your lab's folder>        # your brief gives it
node build/dev/sim/lab.mjs status         # is it running, what time is it there
```

**Stay inside your lab.** Do not touch other labs, the venue folder yours was
copied from, port 7777, or a real install of mez on this computer (its
service, its data folder). Never stop a program by its name (`taskkill /IM`,
`pkill mez`): other labs run the same programs. Your lab is stopped and
started by its own folder:

```sh
node build/dev/sim/lab.mjs server stop    # your server only, at once, as a power cut stops it
node build/dev/sim/lab.mjs server start
```

## Driving a browser

Each device is a long-lived headless Chromium:

| Device | What it is | Size |
|---|---|---|
| `pc` | the counter till on the venue's PC | 1366x768 |
| `tablet` | a waiter's tablet (touch) | 1024x768 |
| `office` | the owner's laptop, in the back office | 1920x1080 |
| `kitchen` | the kitchen's display, on the Kitchen station | 1920x1080 |
| `bar` | the bar's display, on the Bar station | 1366x768 |
| `phone1`, `phone2` | guests' phones (touch), not paired: they open a table's link | 390x844 |

Your brief may name fewer (`lab.mjs status` lists your lab's). Drive one with:

```sh
node build/dev/sim/do.mjs pc -e 'CODE'
node build/dev/sim/do.mjs pc <lab>/steps/sign-in.mjs
```

CODE, and a step file's text, is the body of an async function, not a
module: no `import` (what it needs is in scope below), `await` and `return`
as in any async function. In scope:

- `page`, `ctx`, `browser`: Playwright's, for that device's browser
- `outline(page, { maxText, rootSel })`: a short account of the screen
  (headings, fields with their labels and values, buttons, the visible text,
  alerts), scoped to an open dialog when there is one, else to `main`
- `shot(name, { fullPage })`: saves `shots/<name>.png`, returns its path
- `sleep(ms)`, `pin("2580")` (taps the PIN pad's digits)
- `api(method, url, body)`: the venue's API from inside the page, with the
  page's own device token and staff session
- `BASE` (the address the browsers open, `http://localhost:<port>`), `lab`
  (your lab's folder), `fs`, `errs`

Whatever CODE returns is printed. Console errors, page errors and failed or
4xx/5xx API calls seen during the call are printed as `PAGE-ERRS`: **read
them; an unexpected one is a finding.** The browser stays open between calls,
signed in or not, so walk step by step: outline, act, outline, screenshot.

Write anything longer than a few lines as a file in your lab's folder with
the Write tool and pass its path (shell heredocs mangle backslashes and
quotes). Keep outlines short (`maxText: 600`) and filter them, or they flood
your context.

**Look at your screenshots** with the Read tool: an outline cannot tell you a
label is clipped, two things overlap, a number is misaligned or a button is
too small to hit. Budget them: the screens that matter, at the size they are
used at.

What has cost earlier walks time:

- Sign in: click the person's tile, tap the digits with `pin()`, click
  **Login**. Typing the PIN does not reach the pad.
- The staff session lives in the tab. `page.goto()` to another address drops
  it back to the lock screen; move with the app's own links and buttons.
  `page.reload()` keeps it.
- A staff session lasts 12 hours of the venue's clock: after moving the clock
  far, sign in again.
- Playwright's `click()` on a sticky button scrolls first; if a click seems
  to miss, click the centre of its `boundingBox()` with `page.mouse.click`.
- A native `<select>`: `selectOption`. A `type=date` input: focus it and type
  the digits as DDMMYYYY, or set it with the app's own controls.
- A touch long press: `ctx.newCDPSession(page)`, then
  `Input.dispatchTouchEvent` touchStart, wait, touchEnd.
- Another size for one check: `page.setViewportSize({ width, height })`;
  the next call sets the device's own size back.
- The page's clock is the venue's from each `do.mjs` call on. A page the app
  reloads by itself between two calls (a display choosing its station) shows
  the PC's time until the next call: `page.reload()` in it if the time
  matters.

## The venue's clock

```sh
node build/dev/sim/lab.mjs clock                       # the venue's time
node build/dev/sim/lab.mjs clock "2026-11-17 13:00"    # set it (IST)
node build/dev/sim/lab.mjs clock +1800                 # move it on, in seconds
```

The server follows at once, the browsers from their next `do.mjs` call.
**It only goes forwards**; a time behind the venue's is refused. The trading
day starts at 04:00. The lab runs a test build of the same code with only the
clock made movable (ADR-538).

## People (PINs)

| Person | Role | PIN |
|---|---|---|
| Priya Nair | owner (everything) | 482913 |
| Arjun Mehta | manager (no settings, no devices) | 271828 |
| Meera Iyer | cashier | 4231 |
| Kabir Khan | waiter | 2580 |
| Lakshmi Rao | waiter | 1357 |
| Dev Anand | kitchen | 8642 |
| Anna Thomas | barista (a custom role: orders, payment, kitchen work) | 7531 |

Five wrong PINs in 15 minutes lock that person for a while, three lockouts
hard-lock them (the owner unlocks under Staff), twenty failures lock the
device. Do not lock Priya out by accident.

## What is in the venue

25 dishes in six categories (Coffee, Tea and Coolers, Breakfast, Mains,
Desserts, Retail); seven groups of choices (Milk and Size are required on
some coffees; Coffee extras, Spice level, Sandwich add-ons, Swap the side,
Leave out, with removals and an allergy); stations Kitchen, Bar and an expo
called Pass; courses Main and Dessert; tax classes Food 5%, Packaged goods
18%, Aerated drinks 40% and Exempt items (and GST 5%, which setup made and
no dish takes, in a venue made since Task 28b). Twelve tables, T1 to T8 inside and P1 to
P4 on the patio, each with a guest code (`state.json`, `tableCodes`): a
guest's phone opens `BASE + "/order/t/<code>"`. Cash is rounded to the rupee,
the tip ceiling is 25%, and 16 stock items have recipes.

Three printers, receipt, kitchen and bar, are stand-ins on your lab's own
addresses (`lab.json`, `printers`); what they are sent lands in `prints/`.
`touch prints/bar.down` switches the bar's printer off (its port closed, as a
printer without power); remove the file to switch it on. Your brief says what
day the lab starts on and what has happened before it.

A lab made with no venue (`lab.mjs make --empty`) has only the `pc`, open at
the setup wizard: the walk is the owner's first hour. Creating the venue
spends the lab; another walk of the wizard wants another lab.

## Making things happen through the API

The point of a hand walk is the screen: use the API to set a scene, then do
the thing itself by hand. `client.mjs` in your lab is the simulation's own
client, pointed at your lab: `Actor` signs a member of staff in on a device
from `state.json`; `Till` opens, rings, sends and takes payment; `Kitchen`
works a station's board; `Phone` is a guest's phone. A script of your own,
in your lab's folder:

```js
// <lab>/scene.mjs, run as: node <lab>/scene.mjs
import { Actor, Till, Ledger, INR, state } from "./client.mjs";
const meera = await new Actor("meera", "till").signIn();
await meera.post("/api/v1/shift/open", { total: INR(200000) });   // if no shift is open
const kabir = await new Actor("kabir", "tablet").signIn();
const t = new Till(kabir, new Ledger("walk"));
let o = await t.open({ table: "T4", covers: 2 });
({ order: o } = await t.add(o, "Masala Dosa", 2, ["Hot"]));       // required choices must be given
o = await t.send(o);
console.log(o.id, "T4's guest code", state.tableCodes.T4);
```

Its devices (`till`, `tablet`, `office`, `kitchen`, `bar` in `state.json`)
are the venue's own, not your browsers; both are paired to the same venue.
Every route the server has is in its code:
`grep -rnE '"(GET|POST|PUT|DELETE|PATCH) /' internal/api/*.go`, each beside
its handler. The simulation's scripts (`build/dev/sim/day1.mjs`, `pos.mjs`,
`configure.mjs`) call most of them with the shapes the server takes: read
the call before guessing a body. A body with a field the server does not
know is refused (400 `invalid_request`), and an amount is
`{ minor, currency }` in paise.

## What to report, and how

Your findings go in your FINAL MESSAGE, as text: a subagent cannot write a
report file. So that a long walk does not lose them, keep running notes in
`<lab>/notes.txt` as you go, one line per thing seen, and build the final
message from it. One entry each, in this shape:

```
### <AREA>-<n> [P0|P1|P2|P3] <one-line title>
- Where: screen, device and size, person signed in
- Steps: 1. ... 2. ...
- Expected: ...
- Actual: ... (quote the words on screen or the API's answer)
- Evidence: shots/<file>.png, prints/<file>, a log line, or `file.go:line` if you confirmed it in the code
- Known?: grep docs/KNOWN.md and docs/e2e-audit-2026-11-16.md for its key words first; "known (KNOWN.md line N)" or "new"
```

Severity: **P0** loses or miscounts money, corrupts data, breaks tax
compliance, or stops a cafe trading. **P1** a core flow fails or misleads so
that staff will make mistakes, with no reasonable workaround. **P2** works
but costs time, confuses, or fails in a less common case. **P3** polish.

Three kinds of entry, in three sections:

1. **Bugs**: the app does the wrong thing.
2. **Gaps**: something a real cafe needs on day one or in its first month
   that is missing or half there. Say who needs it and when. (Loyalty, gift
   cards, purchasing, timesheets, memberships and delivery-aggregator
   channels are out of scope for v1: list them at most once, briefly.)
3. **UX**: where the screen is confusing, slow, cramped, inconsistent, easy
   to mis-tap, or says something a cashier would not understand. Judge it as
   the person who uses it: a cashier with a queue, a cook with wet hands, a
   waiter walking, a guest on a cheap phone, an owner doing the books at
   night.

Keep a short **Worked well** list as well: what you tried that behaved
correctly. It says what was actually covered.

Be exact and be honest. Do not report what you did not see. If you are not
sure something is a bug, say so and say what would settle it. Do not pad:
twenty real findings beat sixty guesses. Never use the em dash character in
anything you write; use a comma, colon or full stop.

Your final message: every finding in the shape above, then the counts by
severity, the five findings you think matter most (one line each), and what
you could not test and why.

## Budget

Your brief gives a number of tool calls. Plan the walk to fit it, the most
important things first, and hand back when you reach it even if items remain
(list them under "Not covered"). One step file that does several things and
prints a short, filtered outline beats many single clicks. Look at a
screenshot only when the look of the screen is the question.
