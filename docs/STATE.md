# STATE

> The handoff file between sessions. Rewrite the top four sections at the end of
> every session. Keep it under 60 lines: it is read first, every time. The task
> before the last goes to the top of `docs/HISTORY.md`; what is broken, left out
> or unseen is in `docs/KNOWN.md`, by screen. Neither is read at the start.

## Current phase

**Phase 19 - An instrument, not a menu**, `docs/phases/phase-19.md`,
opened 2026-11-03 (ADR-425): the second design language on every screen.
One typeface (Geist), ink as the one action colour, 12px radius,
name-and-price tiles, no decoration on a working screen, and the kitchen
rebuilt as one flowing board with a pass rail, per-station warn and late
minutes, item-level done, keyboard and bump bar, and an Expo station.
The plan, the research and the fit numbers each task is checked against
are in `docs/design/redesign-2026-11-03.md`. 23 tasks (some in parts);
the till and the kitchen first (Tasks 1 to 14), then a beta, then
receipts, the back office, the waiter, the guest and setup. **`tokens.md`
is the second language since Task 1, and the code renders its values
since Task 2a** (the old sheet is `tokens-mez-2026-10.md`, history). Each
screen keeps its old layout until its task redraws it; a fix uses roles
only, never a hex, and never a retired role (`attention`, `font-serif`,
`font-mono`, `font-script`) in new code.

Before it, **Phase 18 - The mez app for Android tablets**,
`docs/phases/phase-18.md`, opened 2026-11-01 (ADR-409): a native Kotlin
WebView shell in `android-app/` around the screens the PC serves, so a
tablet is full screen, awake, back in mez after a reboot, paired by
scanning and not unpaired by a new address. Tasks 1 to 8 are done (5
in three parts, ADR-416 to ADR-418; 6 in two, ADR-419 and ADR-420; 7 in
three, ADR-421; 8 in three, ADR-422), 9, the browser path (ADR-423), 10,
the words, and 11, the certificate spike (ADR-424). **The phase is built
and owes its human check**: its "Done when", on the venue's own tablets
with the internet unplugged, and an iPad for 9. `make check`
never builds the app; `make android` does (a JDK and the Android SDK).

Before it, **Phase 17 - Every screen at the venue's own size**,
`docs/phases/phase-17.md` (ADR-381 to ADR-408), done 2026-11-01; the
re-run's new findings wait (Open questions). Phase 16 is mostly
`mez-cloud`'s. Before them, **Phase 15 - The owner's WhatsApp**, `docs/phases/phase-15.md`, opened
2026-10-22. Seven tasks; Task 1 (the ADR) and Task 4 (the health summary
over the relay connection) are this repo's, Task 7 is words in both, and
Tasks 2, 3, 5 and 6 are `mez-cloud`'s. Phase 14's tasks that were this
repo's are all done (ADR-313, ADR-315 to ADR-359); its 4d, 7e and 8 are
`mez-cloud`'s and live there. Phase 13's five tasks are built and it owes
its human check: the walk on a real phone below. Phases 00 to 12 are
built; what they still owe is in `docs/KNOWN.md` and in the "Still owed"
list below.

## Last completed task

**Phase 19, Task 12b: the kitchen's head, foot and fit**, 2026-11-03
(ADR-443). The head is one row (56px, 48 on a short screen): the mark, the
station at 28px, All day inline, Sound on or off, Live, the time. The foot
is one row at 1024 too: Change station, the kit's switch in a new `word`
layout ("Sound On"), Lock. No stats on the board. The pager moved to the
pass rail's foot (from 1280) and the pass strip's end (below). The stale
band is mustard with Retry now. **The fit fails on the card**: a
three-line ticket is 423px at 1024 (budget about 280 to 300), so 3, 4 and
4 tickets are whole at 1024, 1366 and 1920, not 6, 8 and 12.
Before it, **Phase 19, Task 12a: the kitchen board**, 2026-11-03 (ADR-442). ADR-091's
three columns retire. The tickets to make (New and Preparing) flow oldest
first down a column and on into the next (CSS columns on `--ticket`), each
card as tall as it needs; one taller than a column continues under "T6 ·
continued"; past the screen the board pages ("Page 1 of 6 · 15 more", "4
more · 1 new" in mustard, Oldest). The pass is a rail from 1280 (ready
tickets with Recall, Coming next, the day's line from 1536) and a strip
of recall buttons below. A card says New (mustard) or Preparing (blue).

## Next task

**Phase 19, Task 13: Kitchen: the card and its time.** Head band in the
state colour with the ticket's name and timer at 40 to 48px on one row;
the chip row; lines at 26px with modifiers at 20px; notes as a box;
removals and allergies in red with a glyph, from the modifier's kind; VOID
and CHANGED chips, CHANGED flashing until tapped; the bar towards late; one
56px button. Warn and late minutes per station in the back office (defaults
8 and 15, bar 3 and 6; domain tests); Waiting from warn, Late as a
whole-card change; the chime, the void's fall, the late reminder switch.
**And the fit 12b measured** (`kitchen-display.md`, "At the venue's
sizes"): a three-line ticket with two modifiers must come to about 280px
at 1024 (320px wide), 320 at 1366 (240 wide) and 300 at 1920 (360 wide) for
6, 8 and 12; today it is 423, about 530 and 500. The walk: `fit.mjs` in
the scratchpad of session 2fbf9f7d (`node fit.mjs fill` moves the day's
tickets to the pass and sends twelve such orders). Comps K1 and K2; the
card is `TicketCard.tsx`.

**Phase 18 is built and owes its human check.** What it owes is
the human's, at the venue: the phase file's "Done when" (the app installed
from the Devices page and paired by scanning with the internet unplugged,
a service run on it, a restart back in mez, the PC given a new address
and every tablet back without a pairing, a browser tablet as before), the
tablets' makes and Android versions (Open questions), the iPad's walk
(Task 9), and before any release carries the app the real key's four
secrets and its fingerprint's variable on GitHub (`docs/releasing.md`).
**The certificate's build** (ADR-424) is a later phase, not opened: its
shape is in the ADR, and the spike's patch is not in the repository. The
next phase is the human's to choose (Open questions).
The AVD `mez_tablet_33` holds the spike's release build (610, Task 11)
signed with 8b's throwaway key, paired as "Tablet TLS" at a scratch TLS
front's address that is gone, **and mez is its device owner, a locked
kiosk**: release it through the way out (two
fingers held, a manager's PIN, "Release it") before uninstalling, which
Android refuses meanwhile. On a walk the offer goes back to the till
after two minutes untouched: tap within that. Start it with `-dns-server 127.0.0.1` to walk with no internet. It is a device
owner no more; `adb shell dpm set-device-owner
com.mezpos.meztablet/.Admin` makes it a kiosk again. Walk on it: two
fingers through the emulator's gRPC
controller (a scratch `touch.py` with the SDK's `emulator_controller.proto`;
the token and port are in `%LOCALAPPDATA%\Temp\avd\running\pid_*.ini`),
since its console and `adb shell input` give one finger. Stop the
emulator with `adb shell sync` first.

**Out of phase, before the venue's install: the re-run's other two P1s**
(TBS-20 is fixed), TBS-21 (the approval sheet: scrolled, the cashier
chosen, the waiter and kitchen listed) with TILL-26, and TILL-25 (a
percentage discount keyed from the right, the approval never restating
it). The 20 P2s and 35 P3s wait on the human (Open questions). Phase 17 is
done; Phase 16 is mostly `mez-cloud`'s. Each screen is checked by eye at
1024x768 and 1366x768 before it is ticked: the audit's walk (a demo venue
from `mez setup -demo-menu` in a scratch data directory, a scripted
Chromium) is how. Tailwind's variant order bites (ADR-382): a pixel
breakpoint never shares a property with `xl:` or `short:`.

**The human's, at the venue:** the walk of ADR-366 and ADR-367 on the venue PC (the first
item in `KNOWN.md`): the installer is
`mez_v0.2.0-beta.2_windows_amd64_setup.exe`, from the draft release of
2026-11-02 (all of Phase 17, the waiter's payment fix). Not beta.1's, which
has none of Phase 17 and fails every waiter payment, nor any untagged one.
Install it over the old one
(no uninstall: `C:\ProgramData\mez` and `config.toml` are kept), take
`relay_url`, `relay_key` and `public_url` out of
`C:\Program Files\mez\config.toml` (relay.jskin.in is gone since
2026-11-02, ADR-411; until then the PC retries it once a minute, harmless),
restart the PC, click the shortcut, then pair the venue to mez Cloud with
a code from app.mezpos.com (the venue `nofiltr`, so
`nofiltr.mezpos.com`; Devices, **Connect to mez Cloud**), then the walks
ADR-372 to ADR-379 list there. mez Cloud's box runs its 8i3b2b build:
pairing, backup and the back office from away work; Phase 15's messages
are built there and not deployed. Every item the audits owed in code is built (ADR-372
to ADR-379); what remains in `KNOWN.md` is small and waits on a walk.
Otherwise **nothing in this repository is next by itself.** Phase 15's Tasks 2,
3c's cloud half, 5 and 6 are `mez-cloud`'s: open that repository and
follow its `docs/STATE.md`. Task 7, the words, waits on a real
close-of-day message. Here, when next at a screen: walk the Shifts
card's **Open on** rows (tick a day, set 17:00 to 02:00, see "next
morning", save, reload), **not yet looked at in a browser** (`KNOWN.md`).
Phase 14's remainder is in `mez-cloud` too (mez Cloud runs on its
Contabo box since 2026-10-21; 8i3b2b and 8h3 there wait on a sender of
codes, the human's to set up). This repository is also touched when:
- **a change to `web/shared`** is a change to `mez-cloud`'s account area too:
  its bundle reads mez's tokens, preset, fonts, `ui/Button`, `ui/Card`,
  `ui/Logo`, `ui/Money`, `ui/StatusChip` (its `cloud` vocabulary, ADR-351),
  `screens/setup/fields`, `api` and `screens/setup/recover-logic`
  from this checkout (its C-031), and its build breaks if they do;
- `mez-cloud` needs a shape cloudkit does not have: add it here first,
  with an ADR, then use it there (its `CLAUDE.md` says so);
- the back office is handed a session in its fragment (ADR-355): a
  change to `web/shared/auth` is a change to what the cloud hands it;
  and the cloud's build must embed mez's bundles (`-tags frontend`)
  for a mirror there to show a screen (ADR-353);
- 7e there is built: the wizard's wait for the email link (ADR-342):
  ADR-348 has the shape, and until then the wizard shows its words as a
  refusal and the owner chooses the venue again by hand;
- the service opens: take "**mez Cloud is not taking venues yet**" out
  of `deploy.md`;
- this module is tagged with cloudkit in it, so that `mez-cloud`'s
  `go.mod` can name the tag and drop its `replace`. Tagging and pushing
  are the human's.
Here, by itself: the walk of ADR-343's seven changes (below), a
rotation walked with `pairstub -rotated` (pair, sign in from away with
`GET /dev/assertion`, see `public_key` in `cloud.json` change), and a
restore that skips invoice numbers ahead, which waits on the accountant.
**To walk "The PC died" on one machine:** `RELAY_SECRET=<48 hex>
bin/pairstub.exe -listen 127.0.0.1:7812 -bucket-fake 127.0.0.1:7813`
(build it with `go build -o bin/pairstub.exe ./build/dev/pairstub`);
`MEZ_OWNER_PIN=246813 bin/mez setup -data-dir OLD -name ... -owner Priya
-timezone Asia/Kolkata -demo-menu`; `bin/mez -data-dir OLD -listen-addr
127.0.0.1:7791 -cloud-url http://127.0.0.1:7812`; the tablet is a
browser profile at `127.0.0.1:7791`, paired with setup's code; pair the
venue with the code WXYZ2345 (`POST /api/v1/cloud/pair`); wait 45
seconds; kill it; `bin/mez -data-dir NEW` with the same two flags, so
the same address; the wizard in another profile at
`localhost:7791/setup#token=<NEW/setup-token>`, which is another origin
and holds nothing. The account is +919876500000 and its code 123456.
Run `make build-web` first.

**A mirror killed and not stopped leaves `mez-mirror-*` in the system's
temporary folder, and one left there fails
`TestAMirrorNobodyIsLookingAtAsksNothing`.** After walking a mirror, stop
it with Ctrl-C, or remove what it left. To walk one: `mez setup
-demo-menu` into a scratch data directory, a `backup.json` there naming a
folder, `bin/mez -data-dir` long enough to back up, then `bin/mez mirror
-from <folder> -state-dir <dir>`.

**Task 4d is `mez-cloud`'s**: that repository does not exist yet, and
its first commit copies this phase's cloud tasks there. ADR-318 has the
request and the answer `POST /v1/pair` must give, and ADR-323 the
assertion it signs (`cloud.NewAssertion`, `cloud.SignAssertion`) and
ADR-324 how it is presented and what is sent after. To
walk pairing: `RELAY_SECRET=... bin/relay`, `go run
./build/dev/pairstub`, and `bin/mez -cloud-url http://127.0.0.1:7802`.

**The human's own relay at relay.jskin.in is retired** (ADR-411,
2026-11-02): the containers and `/opt/mez-relay` with its secret are
deleted, so no key it signed works again. mez Cloud's relay
(`*.mezpos.com`) is the one venues use. Left to the human: the DNS
records `relay` and `*` in the `jskin.in` zone (first), then the Hetzner
server `mez` and its firewall, and the Cloudflare DNS token that was in
the relay's `.env`. Task 4's walk of the back office from away, on a real
phone over mobile data, is now made through mez Cloud.

Still owed from before, in the order that unblocks the most:
1. **The drawer.** `mez --test-print <ip> -drawer`, then a cash sale; no
   drawer was at the venue on 2026-10-08 (`hardware.md`, ADR-282).
2. **Publishing `v0.2.0-beta.2`.** Tagged 2026-11-02 on `1e76ca26`
   (build 508), the Release workflow's first run: all five jobs green in
   seven minutes, a draft pre-release with the builds, the installer,
   `mez.service`, `docker-compose.yml` and the checksums (checked), and
   `ghcr.io/mez-pos/mez:0.2.0-beta.2`. Its notes are cut to a summary
   (ADR-410). The human publishes it once the venue's walk passes on its
   installer, and first makes the image's package public under
   **Packages** (it starts private; an anonymous pull is refused). The run
   put the Docker build's own record (`.dockerbuild`) in the release; it
   was taken out of the draft and its checksums by hand, and the workflow
   now downloads its two artifacts by name. **The Release workflow is
   enabled**: a pushed tag publishes an image and a draft. **The
   repository is github.com/mez-pos/mez**, public since 2026-11-02,
   its history rewritten on 2026-10-20 and not to be rewritten again. Since
   2026-11-01 its commits are credited to `byjoellobo` (the email moved, no
   rewrite) and CI on `main` passes on Linux again: three tests that failed
   by chance, and a race in the backup's probe that took a first copy
   landing mid-look for a lost destination.
3. **Phase 12's "done when"**: a clean Windows machine, the downloaded
   installer, a first printed invoice in under ten minutes.
4. The human checks phases 09 to 11 owe, and the questions below.
5. The product's domain is `mezpos.com` (ADR-313): mez Cloud's relay
   answers for `*.mezpos.com` since 2026-10-21. `relay.jskin.in`, the
   human's own relay from Phase 13, is retired (ADR-411, 2026-11-02). A
   table code printed while the venue used it names `nofiltr.jskin.in`
   and is reprinted once the venue is paired to mez Cloud (ADR-342).

**Do not move Litestream past v0.5.15 without running the tests on
Windows.** `make check` embeds whatever `web/*/dist` holds: run `make
build-web` before walking a screen against `bin/mez`.

Still owed from phase 11, its human check and:
- **No real charge has been made yet** (ADR-221): with test keys, on a phone, Pay
  online on a bill, a share from two phones, and Pay on an order paid first.
- **Ordering to collect, end to end, with a gateway's test keys**: make the code
  on the Floor plan, scan it, order, pay, see the code, find it under To collect,
  Handed over. None of 5f2 to 5f4 has been seen against the real binary.

## Known broken / in progress

- **The back office from away is built and unseen on a real phone**
  (ADR-306 to ADR-311, ADR-314). mez Cloud's relay runs it; the human's
  own is retired (ADR-411).
- **Between phases (ADR-256 to ADR-262): the first security review and
  what the owner decided.** A till's line is priced from the menu on the
  server; a relay must be TLS; revoking a device cuts its stream; the log
  masks table codes; the toolchain is go1.26.8 (ADR-256 to 258). Then:
  printers on the LAN only and the data directory the owner's on Windows
  (259); a failing PIN hard-locks until a manager or `mez unlock` clears it,
  six digits for powerful roles (260); a tip over the venue's ceiling needs
  a manager (261); a guest's phone holds a session for the sitting (262).
  Only the LAN's plain HTTP is left, for phase 12. Walked in a browser
  against the dev venue on 2026-10-07: a first phone lands, orders, is
  accepted and reads the bill; a second phone at the open table sees "Ask a
  member of staff", its order is a "New phone at Table T3" request, and
  acceptance hands it a session; Kabir hard-locked shows Locked on People
  and Unlock lets him sign in; a ₹100 tip on ₹150 warns, opens the approval
  sheet, Priya approves, the event carries her id and Audit lists it. No
  console errors on any screen.

- **Between phases (ADR-255): the screens now fit 1024 to 2560 wide and 768
  tall.** Fluid `w-side`, `w-rail`, `w-panel` widths, auto-fill card grids, a
  `short:` variant, script lines out of the working chrome (tokens.md,
  "Layout"). Checked in a browser at 1024, 1366, 1920 and 2560 on the main
  screens; the back office's menu, stock, settings, people and printers
  screens were not walked at 1024 and may still show a tight column.

- A dev server left running blocks `make check` from rebuilding `bin/mez`: stop it first.
- The relay: no load test, no backup of its signing secret, a `democafe` test key. Its
  1200 a minute per venue is under what a full room's phones ask (ADR-246).

## Open questions for the human

**What comes after Phase 18?** (2026-11-03.) Built here and waiting on
a choice: the HTTPS build ADR-424 shapes (a phase of its own: the
certificate at setup, the second port, the app's pin, the proof for a new
certificate); the Phase 17 re-run's two open P1s (TBS-21 with TILL-26,
TILL-25, under "Out of phase" above); its 20 P2s and 35 P3s (below).

**The second design language is decided** (ADR-425, 2026-11-03) and
Phase 19 is open; nothing here waits on the human but the choice of when
the venue takes the beta after Task 14. The HTTPS build (ADR-424) and the
re-run's open findings (above) wait behind it or beside it, as the human
chooses.

**The venue's tablets** (Phase 18; Task 2 went ahead on minSdk 29, as
made): make, model, Android version, Android System WebView's version,
Play Store or not. They set `minSdk` and the oldest WebView the app
accepts, and whether Android 17's local network prompt is met at the venue.
(The app's id is answered: `com.mezpos.meztablet`.)

**Where do the re-run's findings go?** (Phase 17 Task 33, 2026-11-01.)
3 P1, 20 P2 and 35 P3 are in `docs/design/ui-audit-2026-10-31.md`,
"Re-run, 2026-11-01". The P1s are put next above. For the rest: tasks
added to Phase 17, a new phase before Phase 16, or after it.

None other is open. The fourteen that stood here were answered on 2026-10-13
(ADR-341 for where `mez-cloud` lives, ADR-342 for the rest). Two answers
wait on the human's accountant before anything is published or built on
them: prices shown before GST, and a restore skipping invoice numbers
ahead. The one that waited on real tablets, whether the server should
answer to a name, is built: `mez.local` (ADR-379), to be seen on a phone.

**Decided and not built** (ADR-342): a restore skips invoice numbers
ahead and audits the gap. ADR first, and the accountant's word before
it. The other seven were built on 2026-10-13 (ADR-343), **and none was
looked at in a browser**: the "incl." tax rows on the rail, the cash row
on a 200.00 bill, the Z-report slip after a credit note, the Menu pill
for a manager, the mirror's pill, and a station with no printer sending
a ticket with the Print queue left at nothing. Walk them when next at a
screen. Migration 00056 gives `menu.edit` to existing managers.

---

## Phase progress

- [x] 00 to 08 - Skeleton, server, SQLite, domain, API, shell, terminal, payment, floor and kitchen
- [ ] 09 - Shift, blind drawer count, Z-report, tips (built; owes its human check)
- [ ] 10 - Back office: menu editor, inventory, reports (built; owes its human check)
- [ ] Rebuild - the screens follow the mez design (built; owes the owner's walk)
- [ ] 11 - Relay service, outbound tunnel, guest QR ordering (built; owes its human check)
- [ ] 12 - Installer, Windows Service, Docker, Litestream, docs (built; owes its human check)
- [ ] 13 - The back office from anywhere (built; owes its human check)
- [ ] 14 - mez Cloud: the account, the pairing and the switch (this repo's tasks are done; 4d, 7e and 8 are `mez-cloud`'s)
- [ ] 15 - The owner's WhatsApp (Tasks 1, 3a and 4, this repo's, done: ADR-360 to ADR-362; 3c is this repo's next; 2, 3b, 5 and 6 are `mez-cloud`'s; 7 waits on them)
- [x] 17 - Every screen at the venue's own size (done 2026-11-01; the re-run's new findings wait, above)
- [ ] 18 - The mez app for Android tablets (built 2026-11-03, ADR-409 to ADR-424; owes its human check at the venue)
- [ ] 19 - An instrument, not a menu: the second design language (opened 2026-11-03, ADR-425; Tasks 1 to 12b done, ADR-426 to ADR-443; Task 13 next)
