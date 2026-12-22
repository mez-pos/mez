# Running mez

mez is one binary. It needs no database server, no Docker and no
internet connection. Put it on the machine behind the counter, start it, and it
serves the register on port 7777.

This page covers starting it, where it keeps your data, every setting, and
what to do when it will not start. For installing it on Windows, Linux, Docker
or a domain with HTTPS, and for backups and upgrades, see
[`deploy.md`](deploy.md).

## Getting a binary

Download the one for your platform, or build it:

```sh
make dist
```

That produces four binaries in `dist/`, none of which need anything installed
alongside them:

| File | Runs on |
|---|---|
| `mez_<version>_windows_amd64.exe` | Windows 10 and 11, 64-bit |
| `mez_<version>_linux_amd64` | Linux, 64-bit |
| `mez_<version>_linux_arm64` | A Raspberry Pi 4 or 5 |
| `mez_<version>_darwin_arm64` | macOS, Apple silicon |
| `mez_<version>_darwin_amd64` | macOS, Intel |

On Windows the installer is the easier way in, on a Mac the package, and
there is a Docker image:
[`deploy.md`](deploy.md#getting-a-binary) lists everything a release holds.

Building needs Go 1.25 or newer, Node 22.12 or newer, and `make` with `sh` on
the path. On Windows that means Git Bash or WSL, not `cmd.exe` or PowerShell.

Two builds of the same commit produce byte-identical binaries, so you can check
that what you are about to run matches the source it claims to come from.

## Setting up, once

**In a browser.** Start `mez` in a terminal. With no venue yet it prints a **setup link**,
`http://localhost:7777/setup#token=...`: open it in a browser **on that
machine** (`mez setup-link` prints it again). The link carries a token kept
in the data directory, so that only someone who may read that directory can
make the venue. It opens the setup wizard: the venue's
name, currency and time zone; tax and invoice numbering; your name and a PIN;
a receipt printer and a test page; and at the end the address and a pairing
code for a second device. It ends with you signed in at the till. The wizard
only works from the machine itself, at `localhost`: from any other device it
says where to go. **In a container** no browser is at the machine, so any
browser that opens the setup link may make the venue; `docker compose exec
mez /mez setup-link` prints it (`deploy.md`, "Docker"; ADR-739).
Reload the page before pressing **Create the venue** and what you typed is
lost; nothing has been made until then.

**From a terminal**, for a demo cafe, a script, or a server with no browser
of its own (a headless box, one behind a proxy). Before the first
run, create the venue, its owner and the code that pairs the first device.
Do this on the machine itself: being sat at it is what the command trusts,
because nothing else exists yet to authorise it.

```sh
./mez setup -name "Filter Coffee House" -owner Priya -timezone Asia/Kolkata
```

It prints the venue, the owner, a PIN it drew for them, and a pairing code
that works for ten minutes:

```
  Database    /var/lib/mez/mez.db
  Venue       ven_7K3M9QX2
  Owner       stf_A1B2C3D4
  Owner PIN   418362   (drawn now: write it down, then change it in the back office)
  Pairing code 6QG8-3BA9   (expires 9:44 AM IST)
```

Write the PIN down: it is shown here and never again. To choose one instead,
set `MEZ_OWNER_PIN` in the environment for the setup command; it is then not
printed at all. The `-owner-pin` flag does the same, but a PIN on a command
line stays in the shell's history, so prefer the environment.

A venue that charges tax says so here, since an invoice cannot be issued
without it:

```sh
./mez setup -name "Filter Coffee House" -owner Priya   -tax-profile gst_in -tax-registration 29ABCDE1234F1ZW
```

`./mez setup -h` lists the rest: currency, financial year, the legal name
for invoices, and what the first device is called. Every answer is checked
before anything is made, so a refusal ("the venue needs a name: pass
-name") leaves no data directory and no database behind: fix the flag and
run it again. Running it a second time on the same database refuses: one
machine serves one venue, and `mez pair` makes a further code.

Pair the back office first, with `-device-kind back_office`: the back office's
**Devices** screen is where every other device's pairing code is made. A
first code for a till still works for selling, but leaves no screen to pair a
second device from. If that is what you did, `mez pair` makes another code at
the machine, with no sign-in:

```sh
./mez pair -device-kind back_office -device-name Office
```

`-device-kind` is `terminal`, `kitchen` or `back_office`, and the name is
optional. Run it as often as needed; each code lasts ten minutes and pairs one
device. It takes `-data-dir` as the server does, and works while the server runs.

Five wrong PINs for one person lock them out for fifteen minutes; the third
time in a day, they stay locked until someone who manages staff clears it
(ADR-260). The **Staff** screen shows either lock, with the minutes left of
the first, and **Unlock** in the person's menu clears either. If every
person who could is locked, or nobody is at the back office, `mez unlock`
clears one at the machine, with no sign-in, by the id the Staff screen
shows, and says which lock it cleared:

```sh
./mez unlock -staff stf_A1B2C3D4
```

It says the person is not locked only when neither lock holds.

Twenty wrong PINs on one till, whoever's, lock the till itself for fifteen
minutes: nobody signs in on it. **Devices** shows it as Locked, with the
minutes left, and **Unlock** in its menu clears it (at the venue only, not
from away); so does `mez unlock -device` at the machine. Run `mez unlock`
alone to see who and what is locked now, with the ids to clear each by:

```sh
./mez unlock
./mez unlock -device dev_A1B2C3D4
```

A forgotten PIN is reset on the **Staff** screen by someone who holds more
than the person does: a manager resets a waiter's, an owner a manager's, and
only another owner an owner's. A venue with one owner who has forgotten
theirs has nobody to ask, so `mez reset-pin` gives a new one at the machine
(ADR-304). Run it with nothing to see who there is and their ids, then with
the id:

```sh
./mez reset-pin
./mez reset-pin -staff stf_A1B2C3D4
```

It prints a new six-digit PIN, once. The person is signed out everywhere and
any lock on them is cleared; they sign in with it and change it under Staff.
The PIN is drawn, not typed on the command line, so it is not left in the
shell's history. Anyone who can run commands as the account that owns the
data directory can do this, which is the same trust `mez pair` and
`mez unlock` rest on: keep that machine and that account to people who may.

`-demo-menu` makes the venue a demo cafe for trying it out: a menu, twelve
tables in two areas, and a person for each role (a manager, a cashier, a
waiter and a kitchen cook), each with a PIN drawn at random and printed
once, as the owner's is. Its menu is priced in rupees, so it takes
`-currency INR`, the default; with another currency `setup` refuses it
and says which to leave out. The menu and the people are a demo's, so
never use `-demo-menu` on a venue that sells.
[`deploy.md`](deploy.md#first-run-on-any-platform) lists every flag.

## Starting it

```sh
./mez
```

It prints a line per event to the terminal and stops on Ctrl+C, finishing any
request that is already in flight before it exits.

Then open `http://localhost:7777` on the same machine, or
`http://<the machine's address>:7777` from a tablet on the same network.

Five addresses are served:

| Address | What it is |
|---|---|
| `/` | The register (the till), for staff |
| `/kitchen` | The kitchen display, for a screen paired as a kitchen device |
| `/backoffice` | Menu, staff, reports and settings, for the owner |
| `/order` | The guest ordering page, opened from a QR code |
| `/setup` | The setup wizard, once, from the machine itself only |

A pairing code is made for one kind of device and works only on that
address: a kitchen code typed into the till is refused and says so.

A binary built without the apps (no `-tags frontend`, as `go build` alone
gives) serves a placeholder page instead, and says so at startup on the line
reading `serving placeholder frontends`. `make dist` always includes them.

## A day at the till

What a service looks like once the venue is set up. Every step below was
walked against the demo venue on 2026-10-07, and step 3 in a lab on
2026-11-26.

1. **Open the shift.** The till asks for it before the first order: count
   the float by denomination and press **Open the shift with** the figure counted.
   Anyone who may take payment can open it.
2. **Take orders.** Tap a dish to add it; tap the dish's card for its
   choices, course and a kitchen note. **Takeaway** is the default;
   **Dine-in** comes from the **Tables** screen (**Seat and order**), where
   the table then shows as Seated, Ordered, Paying or To clear on every
   till. **Send to Kitchen** puts the lines on the kitchen display (a
   station with a printer gets a ticket too); **Save Order** holds the
   ticket to come back to.
3. **When a party changes.** On **Tables**, pick the party's table. **Change
   guests** (under the three dots; **Guests** on a waiter's tablet) counts
   them again when someone arrives or leaves, until the bill is invoiced.
   **Move** takes the party to a free table. **Join** puts tables together:
   tap a free table to give the party more room, or tap a table that has
   guests of its own to put their order on this party's bill. That one
   asks first ("Join T7's order to T4's bill?") and says what will go,
   because it cannot be undone: the other table's order ends, its dishes,
   guests and kitchen tickets are on the one bill, and the kitchen's
   printer prints a MOVED slip. To pay apart afterwards, split the bill
   when it is paid. A table with a payment, a discount or a named buyer
   on its order is not joined until that is undone; the till says which.
4. **Take payment.** **Pay** opens the tender screen: cash with quick
   amounts and the change to return, card, or UPI (**Collect by UPI**, then
   **Mark as paid** once the guest's app says so), a tip apart from the
   bill, and **Split Bill** by item or by amount. Where the venue has given
   its UPI address (back office, Settings, **Paid from a phone**), Collect
   by UPI shows a code with the amount in it, the tip too, for the guest
   to scan; on a waiter's tablet it is **Show the code** on the bill, for
   the share being collected. The code only fills in the amount: mez is
   not told when the guest has paid, so look at their phone, or yours,
   before **Mark as paid**. The invoice is numbered
   as the payment lands and the receipt goes to the print queue.
5. **Guests' own orders.** With a table code scanned, a phone's first order
   shows at the till as a **table request** in the top bar: **Accept and
   send** puts it on the kitchen display and the phone sees it move from
   "with the kitchen" to "ready".
6. **Watch the print queue.** **Not printed N** in the top bar is what is
   waiting for a printer; open it to retry or to see why.
7. **Close the day.** Someone with `shift.manage` (the owner or a manager;
   not a cashier) opens their name, top right, then **Close the shift**:
   count the drawer, see it against what was expected, and **Close the
   day**. The Z-report is issued and printed, and is on the back office's
   **Z-reports** screen with the day's exports.

## Where your data lives

Everything the server owns (the database, the menu's photos and the logs)
sits in one directory:

| Platform | Default |
|---|---|
| Windows | `C:\ProgramData\mez` |
| Linux and macOS | `./data`, in the directory you ran it from |
| Linux, under the systemd unit | `/var/lib/mez`, which the unit sets |
| macOS, from the package (a binary inside `mez.app`) | `/Library/Application Support/mez`, the account `_mez`'s alone (ADR-733) |
| Docker | `/data` in the container, the volume `mez-data` |

Every command that reads the venue (`setup`, `pair`, `unlock`, `reset-pin`, `restore`,
`go-back`, `setup-link`, `table-codes`) looks in the same place, and takes
`-data-dir` when the server was given one.

One server has the directory at a time (ADR-556). A second started on it,
by hand beside the service or on another port, is refused before it
touches anything, and is told which holds it and how to stop that one.
`mez restore` and `mez go-back` hold it too while they work, so that no
server starts on a database half put in place, and are refused while a
server runs. The other commands run beside a server, as they always have.

The server keeps that directory to itself: on Windows only administrators,
the service's own account and the account that ran setup can open it, and
elsewhere it is mode 0700.

Inside it: `mez.db` (with `mez.db-wal` and `mez.db-shm` while it runs),
`photos/` for menu photos, `logs/`, and `mez.lock`, which says which mez
has the directory while one does and is empty when none does; leave it
where it is. With a backup turned on there is
also `backup.json`, which says where it goes and may hold a bucket's
secret, Litestream's working files, whose names begin
`.mez.db-litestream`, and `backup-whole.json`, when a backup last had
everything, which the days of sales at risk are counted from (ADR-557);
leave them alone. [`deploy.md`](deploy.md#backups)
says how to turn the backup on, what it covers, and how to get a venue
back with `mez restore`.

A venue paired to a mez Cloud account also has `cloud.json` there
(ADR-318, ADR-319). It holds the venue's key to the relay and the key to
its backup's bucket, so it is as private as the database. mez reads it
when it starts and takes from it where the relay is, that the back office
is carried, and the venue's address; `relay_url` in the settings file, if
it is set, is used in its place and the log says so. If the file is
damaged mez does not start and says which file: pair the venue again, or
delete the file to start with no pairing. The till does not need it.

Logs are in `logs/` inside it, as `mez.log`. The current file is rotated to
`mez.log.1` once it reaches 8 MB, and five rotations are kept, so the logs
never grow past about 48 MB.

A screen that failed to draw on a till, a kitchen display or the back office
is written there too, as an error line, `"msg":"a screen failed to draw"`,
naming the device, the app, the screen's address, the part that failed
(`where`: route, rail, pay, modal or root) and the error with its stack
(ADR-402). The guest's phone does not report.

## Changing the port, and everything else

There are four places a setting can come from. Each one beats the ones above it:

1. The built-in defaults
2. `config.toml`, beside the binary (on a Mac with the package, in
   `/Library/Application Support/mez`, since the binary is inside
   `mez.app`, which an upgrade replaces whole: ADR-733)
3. Environment variables
4. Command-line flags

So, to move the server to port 8080, any of these will do:

```sh
./mez -listen-addr :8080
```

```sh
MEZ_LISTEN_ADDR=:8080 ./mez
```

```toml
# config.toml, next to the binary
listen_addr = ":8080"
```

The full set of settings:

| Setting | Flag | Environment | Default |
|---|---|---|---|
| `listen_addr` | `-listen-addr` | `MEZ_LISTEN_ADDR` | `:7777` |
| `data_dir` | `-data-dir` | `MEZ_DATA_DIR` | platform, see above |
| `log_level` | `-log-level` | `MEZ_LOG_LEVEL` | `info` |
| `log_format` | `-log-format` | `MEZ_LOG_FORMAT` | `auto` |
| `venue_id` | `-venue-id` | `MEZ_VENUE_ID` | empty |
| `relay_url` | `-relay-url` | `MEZ_RELAY_URL` | empty, so no relay |
| `relay_key` | `-relay-key` | `MEZ_RELAY_KEY` | empty; a secret, needed when `relay_url` is set |
| `remote_backoffice` | `-remote-backoffice` | `MEZ_REMOTE_BACKOFFICE` | `false`. `true` lets the back office be opened through the relay, away from the venue (ADR-306). Only the two words are taken. It needs `relay_url`, and a `relay_key` the relay's operator issued for it (`relay issue-key VENUE --remote`): with either missing mez does not start, and says which. From outside, only a back office device and someone who manages the venue get in, and nothing that takes money, closes the day, prints or works the till can be done (ADR-308). Opened that way the back office says "Away from the venue" and offers only what can be done from there (ADR-309). It needs a relay that gives each venue its own hostname |
| `backup_sync_interval` | `-backup-sync-interval` | `MEZ_BACKUP_SYNC_INTERVAL` | `30s`. How often the backup sends what changed, and so the most a dead machine can lose (ADR-315). A length of time with its unit, from `5s` to `10m`; a bare number is refused. Shorter asks more of a bucket, which bills each request. It does nothing until a destination is set in the back office ([`deploy.md`](deploy.md#backups)) |
| `cloud_url` | `-cloud-url` | `MEZ_CLOUD_URL` | `https://api.mezpos.com`. Where a pairing code from a mez Cloud account is exchanged (ADR-318). Nothing is sent there unless someone at the venue types a code. It must be `https`, with nothing after the host. Change it only to pair with a cloud you run yourself |
| `timezone` | `-timezone` | `MEZ_TIMEZONE` | the machine's own for the server; `setup` requires an IANA name |
| `container` | `-container` | `MEZ_CONTAINER` | `false`. The image sets it `true`, and nothing else should: there a browser reaches mez from the container's gateway, never from loopback, so the setup wizard takes any browser that holds the setup link, and its words say Docker's commands (ADR-739). Only the two words are taken. |
| `lan_url` | `-lan-url` | `MEZ_LAN_URL` | empty, so mez offers the addresses it finds on this machine's adapters. The address the venue's devices open mez at on its own network, `http://192.168.1.20:7777`, said in place of them: by Pair a device and its QR codes, the setup wizard's last step and the tables' codes on the Wi-Fi (ADR-741). **Set it in a container**, where the adapters are the container's own and reach nothing on the venue's network, and nothing answers for `mez.local`: without it those screens give no address and say how to set it. `http` or `https`, a host another device can open (not `localhost`, `127.0.0.1` or `0.0.0.0`) and nothing after it. While `listen_addr` is this computer alone nothing is offered, whatever it says |
| `dev_origin` | `-dev-origin` | `MEZ_DEV_ORIGIN` | empty, so no CORS |
| `gateway` | `-gateway` | `MEZ_GATEWAY` | empty, so no gateway; `razorpay` or `stripe` |
| `gateway_key_id` | `-gateway-key-id` | `MEZ_GATEWAY_KEY_ID` | empty; needed for `razorpay`. Stripe has none |
| `gateway_webhook_secret` | `-gateway-webhook-secret` | `MEZ_GATEWAY_WEBHOOK_SECRET` | empty, so no webhook is believed; a secret. Set it where the webhook is made at the gateway: for Razorpay, `<public_url>/order/api/hook/razorpay` and the payment link events; for Stripe, `<public_url>/order/api/hook/stripe`, the `checkout.session.*` events, and the endpoint's signing secret (`whsec_`) |
| `public_url` | `-public-url` | `MEZ_PUBLIC_URL` | empty; the address guests reach the venue at, `https://cafe.example`. A gateway sends a guest back to it after paying. **Needed for `stripe`**, which makes no payment page without it |
| `gateway_key_secret` | `-gateway-key-secret` | `MEZ_GATEWAY_KEY_SECRET` | empty; a secret, needed when `gateway` is set: Razorpay's key secret, or Stripe's secret key (`sk_`). Prefer the environment: a flag is visible to anyone who can list this machine's processes |
| | `-config` | | `config.toml` beside the binary |

Notes on a few of them:

- `listen_addr` is `host:port`. Use `:7777` to accept connections from the whole
  network, or `127.0.0.1:7777` to accept only from the machine itself.
- `log_format` is `auto`, `json` or `text`. `auto` writes readable lines when you
  are watching a terminal and JSON when something is collecting the output.
- `timezone` is an IANA name such as `Asia/Kolkata`. It is used for rendering
  and for deciding which day a shift belongs to; stored times are always UTC.
  The zone database is inside the binary, so named zones work on a machine that
  has never had one installed.
- `dev_origin` is only for developing the frontends. Leave it empty.

Run `./mez -h` for the same list from the binary itself.

### Writing `config.toml`

`config.toml` is a flat list of `key = value`, one to a line, in a text file
beside `mez.exe`. A comment starts with `#`. The key is the setting's name as
the table above has it, with underscores: `data_dir`, not the flag's
`data-dir` or the environment's `MEZ_DATA_DIR`.

A value can be bare, in double quotes or in single quotes. A Windows path is
read as you type it, so these four are the same folder:

```toml
data_dir = "D:\mez-data"
data_dir = 'D:\mez-data'
data_dir = D:\mez-data
data_dir = D:/mez-data
```

In double quotes two things are special, as they are in TOML: `\"` is a quote
inside the value and `\\` is one backslash, so a path written with its
backslashes doubled (`"C:\\ProgramData\\mez"`) is read the same. Nothing
else after a backslash is: `"D:\temp\new"` is that folder, not a tab and a
new line. Two places need care, and mez says which when it meets them:

- A path that ends in a backslash: in double quotes the last `\"` is a quote,
  so leave the backslash off (`"D:\mez-data"`) or use single quotes.
- A network path, `\\nas\mez`: in double quotes its first `\\` would be one
  backslash, so write it in single quotes, `'\\nas\mez'`.

Save it as plain text. Notepad's UTF-8, with or without a byte order mark,
is read, and so is the UTF-16 that Windows PowerShell 5's `Out-File` and `>`
write. A file in another encoding (Notepad's "ANSI" with an accented letter
in it, say) is refused, with how to save it.

Sections (`[server]`), arrays, a value over several lines, a key given twice
and a key mez does not have are refused, never ignored: mez does not start,
and says the file, the line and what to write instead, as in

```
mez: C:\Program Files\mez\config.toml, line 2: unknown key "data-dir": in the file it is data_dir.
```

## Checking that it works

```sh
curl http://localhost:7777/api/v1/health
```

```json
{
  "status": "ok",
  "venue": "ven_7K3M9QX2",
  "started_at": "2026-09-17T16:27:04Z",
  "uptime_seconds": 1,
  "checks": {
    "db": "ok",
    "disk": "ok",
    "printer": "unknown",
    "tunnel": "unknown",
    "backup": "ok"
  }
}
```

`status` answers one question: is this process serving. The checks are reported
separately: `db` is `ok` when the database answers and `failing` when it does
not. `tunnel` is `unknown` on a venue with no relay set, `ok` while the
venue is connected to its relay, and `failing` while it is set and not
connected. `backup` is `ok` while what the venue sells is being copied to
its backup, `failing` while it is not (no backup set, or one that cannot
reach its destination: the back office's **Settings**, **Backup** says
why), and `unknown` while it is starting. A monitor that pages on any
`failing` check pages on a venue with no backup too, which is meant: its
sales are on one disk. `disk` is the disk the data folder is on: `ok`
while it has room for the venue's data (a gigabyte free, or twice the
database where that is more, so the copy an upgrade takes first still
fits), `failing` with less or when the disk cannot be read, read every 15
seconds. `printer` is what the print queue last heard from its printers
since mez started: `ok` while every printer it sent to took its last job
without an error (as a ticket marked printed did: a printer out of paper
takes one too), `failing` while one did not (the **Printers** screen says
which, and why), and `unknown` until something has been sent to a
printer, as just after a start. A printer retired or given another
address, or whose waiting tickets were all let go, says nothing until it
is next sent to. Neither is asked when health is: health never waits on a
disk or a printer, and says what was last found.

Health is open to anyone who can reach the server, so it says only what a
tablet and a watchdog need (ADR-703). On the venue's own network it says
which venue this is, which a tablet checks before it follows the PC to a
new address, and since when it has run (`started_at`, `uptime_seconds`),
which tells a monitor of a restart that `status` alone hides. Through mez
Cloud's relay it says `status` and the checks, no more. Which build is
running, the first thing to establish on a support call, is `mez version`
in a terminal on the computer:

```sh
mez version
```

```
mez v0.1.0
commit 9f1c2b3d4e5f60718293a4b5c6d7e8f90a1b2c3d, built 2026-09-17T21:53:14+05:30
```

The back office says it too, in **Settings**, and a paired device reads
it from `GET /api/v1/version`. Every answer of the API says
`Cache-Control: no-store`, but for the few a browser may keep (the menu,
asked again by its version, and its photos), and a request's path is
logged cut to 512 bytes, so a very long one cannot fill the log.

## Testing your receipt printer

Before your first service, check the printer from the same computer. You do
not need to set anything up first, and the server does not need to be running:

```sh
./mez --test-print 192.168.1.50
```

Use the printer's own IP address; its self-test slip usually shows it (hold
the feed button while switching it on). Port 9100 is assumed; add `:9101` if
yours differs. The printer should print one slip with:

- a line of digits `1234567890...` that fills exactly one line. If it wraps or
  stops short, the paper width is wrong. `-paper 58` is for 58mm rolls; 80mm
  is the default.
- left, centre and right text, bold, underline, and large text
- a barcode and a QR code. Scan both with a phone: the barcode reads
  `INV/26-27/000001`, a first invoice's number as a receipt prints it, and
  the QR code reads `mez printer test OK`.
- a cut at the end

Add `-drawer` to open the cash drawer plugged into the printer as well. The
test page sent from the back office's **Printers** page (or the setup
wizard) leaves the drawer shut and says so: it opens when a sale is paid in
cash. If
nothing prints, the command tells you it could not connect: check that the
printer is on, on the same network as this computer, and at that address.

`-save test.bin` writes the page to a file instead, so you can send it to a
printer shared by Windows as raw bytes (`copy /b test.bin \\THIS-PC\Printer`).

[`hardware.md`](hardware.md) says what a printer and a cash drawer need to
be, how each is connected, and what mez cannot use.

## Stopping it

Ctrl+C, or `SIGTERM` from a service manager. Either way it stops accepting new
requests, finishes the ones already running, and closes everything in the
reverse of the order it opened. It gives itself ten seconds for that and then
exits regardless.

## When it will not start

This is for a server that does not come up. For a printer that is not
found, a tablet that cannot reach the server, Windows's warning about the
installer, guests who cannot order from their phones, and a cash drawer
that will not open, see [`troubleshooting.md`](troubleshooting.md).

**`mez is already running on this data directory`.** Another mez has the
venue's data: the Windows service, the systemd service, a container, one
started by hand in another window, or `mez go-back` or `mez restore` at
work. The words say which, its process,
when it started and where it serves, and nothing was changed (ADR-556). If
you wanted the till, open the address they name: that mez is the venue's.
To start this one instead, stop that one first, as the words say. Never
start a second mez on the same data on another port: two servers on one
venue's data each tell only their own tills and kitchen screens what is
sold, and both write its backup, which is why mez refuses it. For a second
venue on one computer, give it a data directory and a port of its own
(`-data-dir`, `-listen-addr`).

**`mez.lock ... is a link`, `is not a file`, or `is another file's second
name`.** Something that is not mez's own lock is at `mez.lock` in the data
directory. mez does not write through it, and nothing is changed. Move it
away while no mez runs, and start mez again. If you did not put it there,
someone with the account mez runs as did: look at what else they changed.

**`the disk ... cannot lock a file`.** The data directory is on a network
share or a folder shared into a virtual machine, which cannot hold mez's
lock and is no safe place for a venue's database either. Move it to a disk
of the computer mez runs on (`-data-dir`).

**`bind: address already in use`, `Only one usage of each socket address`,
or `forbidden by its access permissions`**, after "another program on this
computer has the port". Something else holds the port. On Windows mez keeps
its port to itself (ADR-746), so this is also said of a program that holds
the port only at `127.0.0.1`, and after three seconds, which a mez that has
just stopped is given to let go. It is not a mez on this venue's data, which
is refused before the port with the words above, but another program, a mez
on another data directory (a second venue, or a copy to try something on),
or a mez from v0.2.0-beta.4 or older, which does not hold its data directory
and so is not named. Find which: on Windows, `netstat -ano | findstr :7777`
gives the process number in its last column, and Task Manager's **Details**
tab names it; on Linux, `sudo ss -ltnp 'sport = :7777'`. If it is an older
mez on this same data, stop it before starting this one, and do not move
this one to another port. If it is another venue's mez, or another program,
give one of them a port of its own (`-listen-addr :7778`).

**`mez: the data directory ...` or `the venue's database ...` on startup.**
The folder mez keeps the venue in cannot be used, and the words say why and
what to do: there is no drive by that letter (a USB stick taken out, a letter
mistyped), or the network folder cannot be reached; a file stands where the
folder should be, or above it; this account may not make or write in the
folder, which on Windows means a terminal opened as administrator, as the
data directory is the service's and its administrators'; the disk is
write-protected; `mez.db` is a folder; or `mez.db` is marked read-only
(clear **Read-only** in the file's **Properties**). The server and every
command that opens the venue (`setup`, `pair`, `unlock`, `reset-pin`,
`table-codes`, `restore`, `go-back`, `service install`) check the folder
before anything else and say this in one line; nothing is made, held or
changed. To keep the venue somewhere else, give mez another folder with
`-data-dir`, or `data_dir` in `config.toml`.

**`mez: ...config.toml, line N: ...` on startup.** Something in `config.toml`
mez cannot read, on that line. The message says what to write instead: the
file's spelling of a key written as a flag or a variable, how to write a path
that ends in a backslash or is on the network, how to save the file. A key it
does not know at all lists the keys it does. It refuses to start rather than
ignore the line, because a setting that is silently dropped is a change you
believe you made. How the file is written is under [Writing
`config.toml`](#writing-configtoml).

**`this venue's data was upgraded by mez v0.3.0, and this mez (v0.2.1) is
older`.** An older mez was started on data a newer one has already
upgraded, as happens when an upgrade went badly and the older installer
was run again. It refuses rather than misread the bills the newer one
wrote, and changes nothing (ADR-552). To carry on, install the release it
names, or a newer one: it opens the data as it was left. To go back to the
older version, `mez go-back` puts back the copy taken before the upgrade,
which the words name, and sets the newer data aside with what was sold
since ([`deploy.md`](deploy.md#going-back), Going back). Where it says "a
newer mez", the release that upgraded it is not recorded: install the
newest. A mez from before this check (v0.2.0-beta.4 and older) does not
check, starts on such data and misreads it: never run one on data a newer
mez has opened.

**`this venue's data was not upgraded, because a copy of it could not be
taken first`.** mez copies the venue's database beside itself before an
upgrade (ADR-553), and does not upgrade one it could not copy. Nothing is
changed. The usual cause is a full disk: free about as much space as the
words say, and start mez again. Or install the release you had, which
opens the data as it is.

**`the upgrade of this venue's data stopped at migration 72 of 72`.** A
migration failed. The ones before it were applied and the rest were not,
each whole or not at all, so the failed one left nothing and no sale is
lost; mez will not start on data upgraded part of the way. The words name
the copy taken before the upgrade: to go back to the release you had,
`mez go-back` puts it back ([`deploy.md`](deploy.md#going-back), Going
back), and a restart that tried the upgrade again keeps that same copy.
Or send the words to
whoever supports your mez: a release that mends the migration carries on
from where it stopped.

**`timezone "...": unknown timezone`.** Use an IANA name such as
`Asia/Kolkata` or `Europe/Lisbon`, not an abbreviation like `IST`.

**The page says "placeholder bundle".** The binary was built without the
frontends. Build them (`make build-web`) and rebuild with `make build`, or use
`make dist`, which always includes them.

## Every command

`mez` alone starts the server. The rest are run at the machine itself, which
is what they trust; each takes `-h`, and `mez help COMMAND` is the same. A
flag or a word mez does not know is said in two lines, with the one probably
meant (`there is no flag -listen-adr. Did you mean -listen-addr?`), and mez
exits with 2; `-h` and `help` exit with 0, and a command that fails with 1,
its reason in the log.

| Command | What it does |
|---|---|
| `mez setup` | Makes the venue, its owner and a first pairing code, once ([above](#setting-up-once)) |
| `mez setup-link` | Prints the address of the setup wizard, with its token, while there is no venue; with one, the till's address. Its port is the one the server serves on, given by flag or not: the last one a server wrote in the data directory's lock, or the settings' when none has run |
| `mez pair` | Makes a pairing code for one more device; `-code-file` writes it to a new file as well, what `mez open` reads (ADR-729) |
| `mez unlock` | Lists who and what is locked by wrong PINs now, with their ids; with `-staff stf_...`, clears a person's lock (the fifteen-minute one or the one that stays until cleared) and says which; with `-device dev_...`, a device's |
| `mez reset-pin` | Lists who works at the venue with their ids; with `-staff stf_...`, gives that person a new PIN, shown once, and clears their lock |
| `mez table-codes` | Lists every table with the code a guest's phone scans, making any that are missing. The back office's Floor plan prints them |
| `mez restore` | Brings a venue back from its backup into an empty data directory ([`deploy.md`](deploy.md#getting-a-venue-back)) |
| `mez go-back` | Puts back the copy of the database taken before an upgrade, so the release before it runs again; `-list` names the copies |
| `mez mirror` | Opens the back office over a copy of a venue's backup, to read, with the venue off ([`deploy.md`](deploy.md#reading-a-backup-without-restoring-it)) |
| `mez service install`, `uninstall`, `start`, `stop`, `status` | The Windows service ([`deploy.md`](deploy.md#windows)) |
| `mez open` | Opens the till in a window of its own, starting the service if the server is not answering, and pairing this computer with an administrator's leave where nothing has paired with the venue yet (ADR-729); what the desktop shortcut runs |
| `mez --test-print ADDRESS` | Prints a test page, with no venue needed ([above](#testing-your-receipt-printer)) |
| `mez version` | Says which build this is, its commit and date, and the Go it was built with (`-version` too) |
| `mez help`, `mez -h` | Lists every command, then the server's flags, each with its default |

## What is known to be missing

[`KNOWN.md`](KNOWN.md) lists, screen by screen, what is broken, left out or
has not been seen working, and [`STATE.md`](STATE.md) says where the build
has got to.
