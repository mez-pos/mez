# STATE

> The handoff file between sessions. Rewrite the top four sections at the end of
> every session. Keep it under 60 lines: it is read first, every time. The task
> before the last goes to the top of `docs/HISTORY.md`; what is broken, left out
> or unseen is in `docs/KNOWN.md`, by screen. Neither is read at the start.

## Current phase

**Phase 20 - Ready to be left alone at a cafe**, `docs/phases/phase-20.md`,
opened 2026-11-16 (ADR-537) at the owner's word: test the whole product as
a cafe would use it, list every bug and gap, and make the task that clears
them. The audit is `docs/e2e-audit-2026-11-16.md`: the money is right (about
7,000 bills in six venues agreed with an independent count to the paisa, no
P0), and a short list stands between this build and a cafe left alone with
it: a credit note refused on any cash bill rounded down (EC-1) and one that
splits GST unevenly (EC-2), a choice below zero that cannot be sold (EC-3),
an old binary that starts on a newer database and no copy before a
migration (EO-1, EO-2), thirteen reachable advisories (EO-4), and the
till's traps (200 keyed for a 200 rupee note is 2.00, ET-2). 50 tasks.

Before it, **Phase 19 - An instrument, not a menu**, `docs/phases/phase-19.md`,
opened 2026-11-03 (ADR-425), **done 2026-11-11** (ADR-531): the second
design language on every screen.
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

**Phase 20 Task 35b4 - An order to collect is shown at the price to
take away**, 2026-11-25 (ADR-631), by the server alone: the menu to
collect answers each dish with its packing in its price, and a round to
collect adds up the same, so the phone's code and its 57.9 KB are
untouched; a table's menu and round are the menu's prices. **Not walked
on a phone**: a lab has no payment gateway, and orders to collect need
one. Before it, the same day:

**Task 35b3 - The till shows the price to take away**
(ADR-630). A tile and the item sheet show what one will be
rung at on the order in front, the dish's price with its packing on a
takeaway or a delivery, by the order's service or what the next will
open as; a ring after the menu's packing changed is a line of its own
(`sameLine` matches on packing). The waiter's order screen is the
till's. Walked in a lab at 1366 and 1024. Before it, the same day:

**Task 35b2b - The owner sets a dish's packing** (ADR-629). The back office's dish form has "Packing to take
away, INR" beside the price (empty and zero both none, a note saying the
price to take away, its own refusal under the box), and the menu's
sheet a Packing column after Price, in the import, the template and the
export; a file from before still reads. Walked in a lab at 1920, 1366,
1024 and 390, then rung: two Masala Chai to take away 147.00, "70.00" on
the paper, 126.00 at a table. **35b2 is done.** Before it, the same day:

**Task 35b2a - A dish keeps its packing, and the ring
writes it** (ADR-628). Migration 00080 (`items.packing`,
also the marker an older mez is refused by); the ring copies a dish's
packing onto every line, unset where it has none; the owner's save
carries `packing` over the API and a save without it clears it; the
till's menu and an order's line answer `packing`; the invoice's line and
the receipt's rate have it. `make sim` as known. **The till and the
guest's phone do not show it yet, so a venue should set none until 35b
is whole.** Two
tests failed once in a full run and pass alone, neither this change's
(`KNOWN.md`). Before it, the same day:

**Task 35b1 - Packing in the projection, as a takeaway
price** (ADR-627). The owner chose the takeaway price
(ADR-626, 2): no line under the dishes. `line.added` carries `packing`,
the dish's packing for one; while the order is takeaway or delivery it
is in the line's price, so discounts, tax (the dish's own rate), a
void's worth and a credit read one price; `Totals.Packing` is a memo
inside the gross. Seating a takeaway takes it off, refused once invoiced
where it would change the bill. Projection 15, no marker migration.
**Nothing writes `packing` yet, so no bill has it**: 35b2 does. Before
it, the same day:

**Task 35a - The ADR for service charge and packing
charge** (ADR-625). Nothing built. **No service charge in
India, under any name**: the CCPA's guidelines of 4 July 2022 bar one
added by default, the Delhi High Court upheld them on 28 March 2025, and
the Division Bench admitted the appeals on 19 November 2026 with no
interim relief; the voluntary payment the judgment allows is the tip,
which mez has (ADR-625, 1, accepted, and in `02-domain.md`'s Money).
Proposed: **a packing charge by the dish**, per unit, on takeaway and
delivery only, carried on `line.added` as the menu had it, its own line
on every document after the discounts, taxed as its dish, its own line
on the Z-report and a column last in the sales file; six questions for
the accountant (ADR-625, 7). Task 35 is split: 35b, the build, waits on
the answers; 35c, a blank tip line on the bill before payment, on the
owner's word. **Researched from the sources the same day (ADR-626):**
packing is in its dish's value by statute (CGST Act s.15(2)(c)); a
packing line is the shape most open to a consumer complaint, so a
**takeaway price is proposed in its place, the owner's choice before
35b**; the tip stands (ITC v. CIT, 2016); and the accountant's files
carry no tips (BO-58, `KNOWN.md`). Before it, **Task 34**, the cash handed over (ADR-624),
now in `HISTORY.md`.

## Next task

**Phase 20 Task 35b5 - Packing on the Z-report and in the files.**
"Of which packing" on the Z-report (`zreport.SumsVersion` moves, the
stored days with it), the sales file's Packing column put last, the
Tally file as it is (packing is booked with its dish); `make sim` rings
a takeaway with packing and reads the paper and the files; the demo
menu has a dish with one; `KNOWN.md`'s entry. It is the last of 35b:
after it a venue may set a packing. After them Task 36,
a buyer's name and GSTIN on a bill, its ADR first. Tasks 33 to 40 are
"What a cafe asks for next" (33, 34, 35a and 35b1 to 35b4 done); the second round's audit fixes are Tasks 42 to
47.
**Two tasks
wait on the owner's accountant**: Task 2b
(ADR-544, 4, has the questions to forward), whether the whole of a bill
rounded in cash books its round-off back on the credit note
(recommended) or leaves it with the venue; Task 7b (ADR-551, 4),
whether an invoice's "Taxable value" may carry an exempt line's value
(recommended: the taxed value only, the exempt value on a line of its
own); and, **to confirm after the build, the owner having chosen to
build on the statute** (ADR-626, 5): that packing is taxed as its dish,
that a takeaway price is one they would defend, and the tip as mez
books it, with BO-58's ledger. **The owner's word** on Task 35c (ADR-625, 8), the blank
tip line. Until then the till refunds a bill rounded down by amount, what
each payment has left, the invoice prints as it does, and, until 35b
is whole, a venue rings packing as a dish. A fix
is proved the way the fault was found:
`make sim` and its known list (the task that clears a finding takes its
line out), a lab for a screen (`build/dev/sim/README.md`, "Hand walks").
**The owner's, too:** ADR-342's question (invoice numbers skipped ahead
after a restore, Task 42). **Do not publish v0.2.0-beta.4 as the build to trade on**
before Tasks 2, 3, 8, 9 and 10 (all done but 2b): it carries EC-1, EC-2, EO-1, EO-2 and EO-4, and
it cannot refuse a newer database, so it must never be run on data a later
build has opened (ADR-552, 4).

**Waiting at the owner's word, from ADR-532's search:** TILL-51, a bill
reopened by voiding its payment can only be closed by paying it again.
Recommended (2026-11-11): a manager's "Write off the balance" that closes
it unpaid, the invoice and its tax standing, the loss its own line on the
Z-report and in the Tally export, not a credit note; the owner is to ask
their CA first. Nothing else from that search is open (ADR-534).

**Waiting at the accountant's word:** the whole of a bill rounded down
in cash is refused as a credit (Phase 20 Task 2b, ADR-544, `KNOWN.md`);
part credits go through since 2a. An invoice's "Taxable value" carries
an exempt line's value (Task 7b, ADR-551, 4).

**The beta is drafted** as `v0.2.0-beta.4` (ADR-536): publishing it, after
the image's package is made public and the installer is walked at the venue,
is the owner's. **Phase 19 is done** (ADR-531): the next phase
is the human's to choose (Open questions). The kit is done for now: 23b8a
to 23b8c (18 of 20, ADR-529); its TECH-39 (P2: the guest's dish sheet
drops the focus on every close) and TECH-40, TECH-41 (P3) wait in
`KNOWN.md`, the owner's to bring forward. The back office is done for now: 23b6, 23b7a and 23b7b (30 of 40,
ADR-526); its BO-45 (P2: a role's switches wait for a Save far down the
page, nothing in view saying so) and BO-46 to BO-55 (P3) wait in
`KNOWN.md`, the owner's to bring forward. The wizard is done for now: 23b4 and 23b5a to 23b5e (35 of 40,
ADR-523); its SET-41 (P2: a lost answer to Create, then mez restarted,
ends at Already set up with `mez pair` the way on) and SET-42 to SET-46
(P3) wait in `KNOWN.md`, the owner's to bring forward. The guest is done
for now: 23b3a to 23b3f (31 of 40, ADR-516; its P1 fixed,
ADR-517), 23b2 (with 23b2a and 23b2b), 23a (with 23a1 and 23a2) and 23b
(with 23b1) are done.

**Before the venue installs v0.2.0-beta.2, the human should know:**
TILL-35 is in it (fixed on main by 23a1, ADR-509, not released). A
counter sale with a cake (any dish in a later course) loses the cake
unless the course is fired from "..." before Pay. GST-25 is in it too
(a guest who orders twice is never told a dish was declined), fixed on
main by 23b2a (ADR-510), and GST-44 (a guest's double tap on View cart
can land on Place order and place the cart unread), fixed on main by
23b3f (ADR-517). A release from main carries all three fixes; cutting one
is the human's.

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
signed with 8b's throwaway key, **and mez is its device owner**
(`dpm list-owners`, 2026-11-07), so a debug build will not install over
it; since 22b5 it has forgotten the gone TLS front (10.0.2.2:7443) and
waits on "Pair this tablet", and it reaches no plain `http` address. Its
way out checks the PIN with a PC it can no longer reach: to walk the
current app, make a scratch AVD from the same image (22b5 did:
`avdmanager create avd -k "system-images;android-33;google_apis_playstore;x86_64"
-d pixel_tablet`, `adb` restarted with `ADB_VENDOR_KEYS` set to
`D:\AndroidSDK\Android\.android\adbkey` so the Play image trusts it with
no prompt), and delete it after: it took 6.3 GB of D:, then 9.4 GB free.
A wipe of `mez_tablet_33` is the other way, the human's to choose.
Release it through the way out (two
fingers held, a manager's PIN, "Release it") before uninstalling, which
Android refuses meanwhile. On a walk the offer goes back to the till
after two minutes untouched: tap within that. Start it with `-dns-server 127.0.0.1` to walk with no internet.
`adb shell dpm set-device-owner com.mezpos.meztablet/.Admin` makes an AVD
with no accounts a kiosk. Walk on it: two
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

**The second design language is built** (ADR-425, 2026-11-03; Phase 19
done 2026-11-11, ADR-531). What waits on the human: when the venue takes
a beta with it (a release), and what comes next: Phase 19's open entries
in `KNOWN.md` (TECH-39 first, the till's pills, TILL-50) as fixes. The HTTPS build (ADR-424) and the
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

**Do all eight of 23b's fix parts stay in Phase 19?** (Task 23b,
2026-11-08, ADR-507.) By Task 23's rule each surface below its
2026-11-01 score is fixed before `DESIGN.md`, and all four of 23b's are;
the back office and the technical audit by one point. They are done in
order unless the human moves some after the phase (23b6 to 23b8, say),
which changes the phase's "Done when".

**Is `DESIGN.md` committed?** (Phase 19 Task 23c, 2026-11-07.) The
phase asks for it; `.gitignore` keeps it, `PRODUCT.md` and `.impeccable/`
on this machine (ADR-381), and `tokens.md` is the repository's record.
23c followed ADR-381 (ADR-530): it is written, on this machine only, and
`tokens.md` now matches the build. Committing it is the human's word.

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
- [x] 19 - An instrument, not a menu: the second design language (opened 2026-11-03, ADR-425; Tasks 1 to 22 done, ADR-426 to ADR-504; Task 23 split in four, 23a walked, ADR-505; 23a2 done, ADR-506; 23b walked, all four below, ADR-507; 23b1 done, ADR-508; 23a1 done, the P0 fixed, ADR-509; 23b2 split in two and done, ADR-510 and ADR-511; 23b3 split in three, 23b3a and 23b3b done, ADR-512 and ADR-513; 23b3c walked, 30 of 40, ADR-514, and two more parts; 23b3d done, ADR-515; 23b3e walked, 31 of 40, ADR-516, and its P1 split out; 23b3f done, ADR-517; 23b4 done, ADR-518; 23b5 split in five, 23b5a walked, 31 of 40, ADR-519; 23b5b done, ADR-520; 23b5c walked, 33 of 40, ADR-521; 23b5d done, ADR-522; 23b5e walked, 35 of 40, ADR-523; 23b6 done, ADR-524; 23b7 split in two, 23b7a done, ADR-525; 23b7b walked, 30 of 40, ADR-526; 23b8 split in three, 23b8a done, ADR-527; 23b8b done, ADR-528; 23b8c run, 18 of 20, ADR-529; 23c done, ADR-530; 23d done, ADR-531; done 2026-11-11)
- [ ] 20 - Ready to be left alone at a cafe (opened 2026-11-16, ADR-537; the audit is `docs/e2e-audit-2026-11-16.md`; 50 tasks; Task 1 done in parts, 1a to 1d3, ADR-538 to ADR-543; Task 2 split in two, 2a done, ADR-544, 2b waits on the accountant; Task 3 done, ADR-545; Task 4 done in two parts, 4a and 4b, ADR-546 and ADR-547; Task 5 done, ADR-548; Task 6 done in two parts, ADR-549 and ADR-550; Task 7 split in two, 7a done, ADR-551, 7b waits on the accountant; Task 8 done, ADR-552; Task 9 done in two parts, ADR-553 and ADR-554; Task 10 done, ADR-555; Task 11 done, ADR-556; Task 12 split in three, 12a done, ADR-557, 12b done in two parts, ADR-558 and ADR-559, 12c done in two parts, ADR-560 and ADR-561; Task 12 done, ADR-557 to ADR-561; Task 13 done, ADR-562; Task 14 done in four parts, 14c in two, ADR-563 to ADR-567; Task 15 done in two parts, ADR-568 and ADR-569; Task 16 done, ADR-570; Task 17 done, ADR-571; Task 18 done in two parts, ADR-572 and ADR-573; Task 19 done in two parts, ADR-574 and ADR-575; Task 20 done in two parts, ADR-576 and ADR-577; Task 21 done in two parts, ADR-578 and ADR-579; Tasks 22 to 32 done, to ADR-622; Task 33 done, ADR-623; Task 34 done, ADR-624; Task 35 next)
