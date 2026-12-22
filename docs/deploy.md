# Deploying mez

mez is one binary and one data directory. Every way of running it below is
the same binary; they differ only in what starts it and where the data lives.

- [Choose where it runs](#choose-where-it-runs)
- [Getting a binary](#getting-a-binary)
- [First run, on any platform](#first-run-on-any-platform)
- [Windows](#windows)
- [macOS](#macos)
- [Linux](#linux)
- [Docker](#docker)
- [On a domain with HTTPS](#on-a-domain-with-https)
- [mez Cloud, or your own relay](#mez-cloud-or-your-own-relay)
- [Guests ordering from their phones](#guests-ordering-from-their-phones)
- [The back office from anywhere](#the-back-office-from-anywhere)
- [Backups](#backups)
- [Is a newer mez out?](#is-a-newer-mez-out)
- [Upgrading](#upgrading)

For every setting, the log files and troubleshooting, see
[`running.md`](running.md).

## Choose where it runs

**Put it in the building.** The machine running mez is the one source of
truth, and every till, tablet and kitchen screen talks to it over the local
network. That is what lets a venue keep selling when its internet is down,
and it is the only way the server can reach printers, which sit on the same
network at TCP port 9100.

| Where | Sells offline | Reaches printers | Use it for |
|---|---|---|---|
| A PC, a Mac or a mini PC at the venue (Windows, macOS or Linux) | Yes | Yes | Running a venue. The recommended setup |
| Docker on a machine at the venue | Yes | Yes | A venue that already runs a home server or NAS |
| A VPS or cloud host, on a domain | **No** | **No**, without a VPN to the venue | Demos, training, trying it out, a back office reached from home |

Guests ordering from their own phones do not change this. The server stays
in the building and dials out to a relay, which is the only part on the
internet: see [Guests ordering from their phones](#guests-ordering-from-their-phones).
A cloud-hosted mez is a demo, not a till.

## Getting a binary

Each release on GitHub, under **Releases**, has these, and a
`mez_<version>_checksums.txt` to check them against:

| File | Runs on |
|---|---|
| `mez_<version>_windows_amd64_setup.exe` | Windows 10 and 11, 64-bit: the installer |
| `mez_<version>_windows_amd64.exe` | The same, without the installer |
| `mez_<version>_linux_amd64` | Linux, 64-bit, with `mez.service` |
| `mez_<version>_linux_arm64` | A Raspberry Pi 4 or 5, with `mez.service` |
| `mez_<version>_macos.pkg` | A Mac, Apple silicon or Intel, macOS 12 or later: the installer |
| `mez_<version>_darwin_arm64` | macOS, Apple silicon, without the installer |
| `mez_<version>_darwin_amd64` | macOS, Intel, without the installer |

and a Docker image, `ghcr.io/mez-pos/mez:<version>` (the version without
its `v`, for amd64 and arm64; there is no `latest`), with
`docker-compose.yml`. There is no release yet; until there is, build them.

Check a download before running it. In PowerShell,
`Get-FileHash .\mez_<version>_windows_amd64_setup.exe -Algorithm SHA256`
and compare it with that file's line in the checksums; on Linux,
`sha256sum -c mez_<version>_checksums.txt --ignore-missing`; on a Mac, in
Terminal, `shasum -a 256 mez_<version>_macos.pkg`, and compare it with its
line.

From a clone (Go 1.25+, Node 22.12+, and `make` with a POSIX shell; on
Windows, Git Bash or WSL), all of them at once:

```sh
make dist
```

The installer is one more step, on Windows, with
[Inno Setup 6](https://jrsoftware.org/isinfo.php): `make installer` (pass
`ISCC=/path/to/ISCC.exe` if it is not on the path). The Mac's package is
one more step on a Mac, with Apple's command line tools
(`xcode-select --install`, for `lipo`): `make mac-package`, which joins
the two Mac binaries into one and builds `dist/mez_<version>_macos.pkg`.

Each one is self-contained: the three web apps and the timezone database are
inside it, and nothing needs installing beside it.

No `make`? The same build by hand:

```sh
cd web && npm ci && npm run build && cd ..
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -tags frontend -o mez.exe ./cmd/mez
```

Change `GOOS` and `GOARCH` (`linux`/`amd64`, `darwin`/`arm64`, `linux`/`arm64`
for a Raspberry Pi 4 or 5) for other machines. Leaving out `-tags frontend`
builds a server that serves placeholder pages instead of the apps.

## First run, on any platform

**Where the server has a browser of its own** (a Windows till, a desktop):
start it and open the **setup link** it prints,
`http://localhost:7777/setup#token=...`, on that machine (the Windows
installer and the Mac's package open it for you; `mez setup-link` prints
it again). It opens the
setup wizard, which asks what `mez setup` takes as flags, finds
a receipt printer, and ends with you signed in and a pairing code for a
second device on screen. It works only from the machine itself, at
`localhost` (ADR-266): not from another device and not through a proxy. In
a container, where a published port never arrives from loopback, the image
says it is one and the wizard takes any browser holding the link
([Docker](#docker), ADR-739). And it needs the token in that link
(ADR-270): the plain address shows where to get it, and asks nothing.

**Everywhere else** (a headless Linux box, a server behind a proxy),
and for a demo cafe: setup runs once, from a terminal on the machine itself,
before the server starts. Pair the **back office** first: it is where every
other device's pairing code is made.

```sh
mez setup -name "Filter Coffee House" -owner Priya -timezone Asia/Kolkata \
          -device-kind back_office -device-name "Office"
```

A venue that charges tax says so now, because an invoice cannot be issued
without it:

```sh
mez setup -name "Filter Coffee House" -owner Priya -timezone Asia/Kolkata \
          -tax-profile gst_in -tax-registration 29ABCDE1234F1ZW \
          -device-kind back_office -device-name "Office"
```

| Flag | Default | Meaning |
|---|---|---|
| `-name` | required | The venue's name, as staff and guests see it |
| `-legal-name` | the name | The registered name printed on invoices |
| `-address` | none | A line of the venue's address, printed on every bill; give it once for each line, up to 3 of 48 characters |
| `-phone` | none | The venue's phone number, printed under its address: one number, 6 to 15 digits |
| `-email` | none | The venue's email address, printed under its phone |
| `-owner` | `Owner` | The owner's name |
| `-owner-pin` | `MEZ_OWNER_PIN`, else drawn and printed | The owner's PIN, 6 to 8 digits; prefer the environment variable, which the shell does not remember |
| `-timezone` | required, unless `MEZ_TIMEZONE` or `config.toml` already names one | An IANA name such as `Asia/Kolkata` or `Europe/London`; the machine's own zone is never used |
| `-currency` | `INR` | ISO 4217: `INR`, `GBP`, `USD`, ... It cannot be changed later |
| `-fy-start-month` | `4` | The month the financial year starts: 4 in India, 1 in most places |
| `-tax-profile` | `none` | `none`, `gst_in`, `vat_uk` or `sales_tax_us` |
| `-tax-registration` | empty | GSTIN or VAT number, required by those profiles. A GSTIN is held to its check digit: one with a character wrong is refused |
| `-keep-gstin` | off | Keeps a GSTIN its check digit refuses, when the certificate prints it so |
| `-tax-pricing` | the profile's | `inclusive` or `exclusive` |
| `-device-kind` | `terminal` | What the first pairing code pairs: `terminal`, `kitchen` or `back_office` |
| `-device-name` | `Counter 1` | What that device is called |
| `-demo-menu` | off | Makes a demo cafe: an 18-item menu priced in rupees (so `-currency INR`, the default), twelve tables, and a manager, cashier, waiter and cook, each with a PIN drawn at random and printed once. Never for a venue that sells |
| `-data-dir` | the platform default | Where the database goes |

It prints the owner's PIN (only once), the tax class the menu starts with
(GST 5%, VAT 20%, Sales tax, or No tax, by the profile: change it or add
others in the back office, Settings, Tax and numbering), and a pairing code
that lasts ten minutes. Running it again on the same database is refused: one data directory
is one venue.

**mez does not issue e-invoices.** A bill may name its buyer and the
buyer's GSTIN (**Bill to**, on the till and the waiter's tablet), which
makes it an invoice to a registered buyer, listed with that GSTIN in the
shift's tax register. A business under e-invoicing (its turnover has
passed the limit the Government sets: 5 crore rupees in any year since
2017-18, as of November 2026) must issue such an invoice with an Invoice
Reference Number from the GST portal, got over the internet at the moment
of issue. mez gets none, and works with no internet, so **a business under
e-invoicing must not put a buyer's GSTIN on a mez bill**: without the
number it is not a tax invoice. A bill with a buyer's name alone, or to
nobody, is not affected. There is no switch for this: mez cannot know a
business's turnover. The back office says the same under Settings, Tax
profile. Ask your accountant whether it applies to you.

`mez pair` makes another pairing code at the machine, any time after setup,
with `-device-kind` (`terminal`, `kitchen` or `back_office`), `-device-name`
(default Counter, Kitchen or Back office, by kind) and `-data-dir` as above. In Docker:
`docker run --rm -v mez-data:/data mez pair -device-kind back_office`.

Then start the server and finish in the browser:

1. Open `http://localhost:7777/backoffice` and enter the pairing code.
2. Sign in with the owner's PIN. Change it under **Staff** (**New PIN**
   on your own row), and add each person who works there with **Add a
   person**: a name, a role and a PIN.
3. Under **Devices**, choose **Pair a device** for each till, kitchen
   display and extra back office, and enter each code on that device. A
   code is for one kind of device: a till opens
   `http://<server address>:7777`, a kitchen display
   `http://<server address>:7777/kitchen`, a back office
   `http://<server address>:7777/backoffice`. **Reserve this computer's
   address in the router** (a DHCP reservation) before pairing them: a
   tablet in a browser keeps its pairing for the one address it was paired
   at, and nothing finds the server for it if that address changes
   ([what the tablets do](#what-the-tablets-do)). **On an Android tablet,
   install the mez app first**, from the same code's first QR when this
   mez carries the app: full screen
   and awake, it finds the server again by itself, can be locked to mez,
   and updates from this computer. An iPad goes on its home screen from
   Safari. Both are in [`hardware.md`](hardware.md#tablets).
4. Under **Floor plan**, make your areas and tables (**Add an area**,
   then **Add a table**); a counter-only cafe can skip this.
5. Under **Settings**, check the venue, tax, invoice numbering, receipt and
   shift rules. Under **Printers**, add each printer and its stations.

## Windows

**With the installer.** Run `mez_<version>_windows_amd64_setup.exe` and say
yes to Windows's question. It is not signed, so Windows first shows
"Windows protected your PC": choose **More info**, then **Run anyway** (the
[README](../README.md#the-windows-installer-and-the-warning-windows-shows)
says what that warning does and does not mean). The installer:

- copies `mez.exe` to `C:\Program Files\mez`;
- registers the service (below), running as `NT SERVICE\mez`, and starts it;
- adds a firewall rule named `mez` for the program, on every kind of
  network, Public included: a venue's wifi is often one Windows was never
  told about (ADR-366);
- puts a **mez** shortcut on the desktop and in the Start menu, which runs
  `mez open` (ADR-366): if the server answers, the till opens in a window
  of its own in Edge (or Chrome), maximised, with no address bar; if it
  does not, the service is started, or waited for while it starts after
  the computer was turned on, and the till opens once it answers. Only
  when that cannot be done does a box say why. Where the venue is made and
  nothing has paired with it yet (a setup whose answer was lost before the
  computer restarted), Windows first asks whether mez may make changes:
  Yes runs `mez pair` for this computer, and the till opens with its code,
  paired, at signing in (ADR-729). Every signed-in user may
  start the service this way; stopping it still takes an administrator.
  Ticking **Open mez full screen** in the installer makes the window a
  kiosk instead: no title bar and no window buttons, for a computer that
  is only a till. Alt+F4 leaves that.
  Double-clicking `mez.exe` itself does the same as the shortcut on a
  computer where the service is installed. Without the service it starts
  the server with no window and opens setting up, or the till; a second
  double-click opens it again. Closing the till leaves the server running
  until you sign out. Started from PowerShell it keeps the window, and
  Ctrl+C stops it.

While it runs, the server also answers for the name **`mez.local`** on the
venue's network (ADR-379): an iPhone, iPad, Mac, Windows PC or newer Android
tablet opens `http://mez.local:7777` whatever address the router gave the
computer, and a device paired at that name keeps its pairing when the
address changes. Older Android tablets use the address the pairing screen
shows, and its QR code.

Running a newer installer over an older one upgrades in place and keeps the
data. Removing mez (Settings, Apps, mez, Uninstall) stops and removes the
service and the firewall rule, then asks whether to delete the data in
`C:\ProgramData\mez`; it is kept unless you answer Yes twice. A
`config.toml` you put beside `mez.exe` is left where it is.

When the installer finishes, leave **Open mez now** ticked: it opens the
setup wizard, with the token that lets the venue be made. Nothing needs a
terminal. The desktop shortcut does not carry the token, so until the venue
exists it shows where to get it: run the installer again (it keeps
everything), or in a terminal opened as administrator run
`& "C:\Program Files\mez\mez.exe" setup-link` and open what it prints.

A venue can still be created from a terminal opened as administrator
instead, before the shortcut is first opened:

```powershell
& "C:\Program Files\mez\mez.exe" setup -name "Filter Coffee House" -owner Priya -timezone Asia/Kolkata `
        -device-kind back_office -device-name "Office"
```

The rest of this section is the same thing done by hand, with the `.exe`
alone.

**Install.** Make a folder such as `C:\mez`, put
`mez_<version>_windows_amd64.exe` in it, and rename it `mez.exe`. In
PowerShell, in that folder:

```powershell
.\mez.exe setup -name "Filter Coffee House" -owner Priya -timezone Asia/Kolkata `
                -device-kind back_office -device-name "Office"
.\mez.exe
```

The data lives in `C:\ProgramData\mez` (the database `mez.db`, `logs\` and
`photos\`). Windows may show a SmartScreen warning for an unsigned binary
built on another machine; choose **More info**, then **Run anyway**.

**Let tablets in.** Allow the port through the firewall once, as
administrator:

```powershell
New-NetFirewallRule -DisplayName "mez" -Direction Inbound -Protocol TCP -LocalPort 7777 -Action Allow -Profile Private
```

Set the venue's network to **Private** in Windows settings, and give the PC a
fixed address (a DHCP reservation in the router) so tablets can always find
it.

**Start it with Windows.** Register it as a Windows service. In a PowerShell
opened with **Run as administrator**, in that folder:

```powershell
.\mez.exe service install
.\mez.exe service start
```

It then starts with the computer, before anyone signs in, and Windows starts
it again when it dies: after five seconds, then thirty, then every five
minutes until it stays up. `mez service status` says whether it is
running, `mez service stop` stops it (requests in flight finish first), and
`mez service uninstall` removes it and leaves the data. Flags given to
`install` are the ones the service starts with, for example
`.\mez.exe service install -listen-addr :8080`; a `config.toml` beside the
binary is read as before.

Warnings and errors go to the Windows event log as well as to
`C:\ProgramData\mez\logs\mez.log`: in Event Viewer, **Windows Logs**,
**Application**, source **mez**. If the till does not open after a start,
look there first: a port already in use is said in words, and so is a
mez started by hand on the same data, which the service is refused beside
(ADR-556) until that one stops; the service is started again by itself.

The service runs as its own account, `NT SERVICE\mez`, which Windows makes
for it: it has no password and no rights over the rest of the computer.
`install` gives it the data directory. It reaches a printer on the LAN and a
USB printer installed on the PC. Keep `mez.exe` in a folder every account
can read, such as `C:\mez`, and not under a user's own folders (Downloads,
Desktop): the service's account cannot open those.

A printer shared from another computer cannot be used at all
([`hardware.md`](hardware.md#two-ways-to-connect-one)). If a printer
installed on this PC is one the service's account cannot open, the service
can run as a Windows user who can:

```powershell
$env:MEZ_SERVICE_PASSWORD = "their password"
.\mez.exe service install -user ".\cafe"
Remove-Item Env:MEZ_SERVICE_PASSWORD
```

That account must be able to write `C:\ProgramData\mez` and must hold the
Windows right **Log on as a service** (Local Security Policy, Local
Policies, User Rights Assignment); install checks neither.
`-user LocalSystem` runs it as the computer's most powerful account, which
needs neither and is not advised for a server guests' phones reach.

**A till on the same PC.** A browser window of its own, with no address bar:

```powershell
& "C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe" --app=http://localhost:7777 --start-maximized
```

Better, `& "C:\Program Files\mez\mez.exe" open`, which finds the browser
itself and starts or waits for the service first (ADR-366): put that in a
shortcut in `shell:startup` to open the till at sign-in. For a computer
that is only a till, `open -fullscreen` (or, with the browser directly,
`--kiosk --edge-kiosk-type=fullscreen` in place of `--start-maximized`)
fills the screen and takes the title bar away: there are then no window
buttons, and Alt+F4 is how it is closed.

## macOS

A Mac at the venue runs mez as a Windows PC does: one package, opened
once; mez starts with the Mac, before anyone signs in, and again whenever
it stops; an icon opens the till. One package for Apple silicon and
Intel, macOS 12 or later. A Mac mini left on behind the counter suits it
best; a MacBook works, plugged in and open (below).

**With the package.** Download `mez_<version>_macos.pkg` from the release
and check it is the one published, in Terminal:

```sh
shasum -a 256 ~/Downloads/mez_<version>_macos.pkg
```

and compare it with its line in `mez_<version>_checksums.txt`. Then open
it. It is not signed or notarized (ADR-732, 2), so the first time macOS
refuses it: it says Apple cannot check it for malicious software or, on
some versions, that it is from an unidentified developer. Choose **Done**
(or **OK**), open System Settings, **Privacy & Security** (on macOS 12,
System Preferences, **Security & Privacy**, **General**), and choose
**Open Anyway** beside the line about `mez_<version>_macos.pkg`. Give your
password, and the installer opens; macOS may ask once more whether to open
it. [Troubleshooting](troubleshooting.md#macos-refuses-the-package) says
what to do when there is no **Open Anyway**. The installer:

- puts **mez** in Applications, with the server inside it;
- sets mez up to start with the Mac, before anyone signs in, and to be
  started again whenever it stops (a LaunchDaemon, `com.mezpos.mez`), as
  `_mez`, an account of its own that has no password and cannot sign in
  (ADR-732, 4 and 5);
- keeps the venue's data in `/Library/Application Support/mez`, which
  only that account may open;
- tells the Mac's firewall to let mez in, whether the firewall is on or
  off, so that turning it on later keeps the tablets in;
- starts mez and opens the **setup wizard** in your browser, with the
  token that lets the venue be made. Nothing needs Terminal.

macOS 13 and later may then say a background item was added, and list mez
in System Settings, **General**, **Login Items** (**Login Items &
Extensions** on macOS 15), under **Allow in the Background**: leave it
on. Turned off, mez does not start with the Mac.

**The till** is **mez** in Applications (and in Launchpad; drag it to the
Dock to keep it at hand). It runs `mez open` (ADR-735): the till opens as
a window of its own in Chrome or Edge, where either is installed, and in a
tab of the default browser where neither is (Safari has no window of its
own). Just after the Mac was turned on it waits for mez, up to 45
seconds, and opens the till once mez answers; only when that cannot be
done does a dialog say why. Unlike Windows' shortcut, it pairs nothing:
where the venue is made and nothing has paired with it yet, the till opens
at pairing, which says to make this Mac's code in Terminal:

```sh
sudo -u _mez /Applications/mez.app/Contents/MacOS/mez pair
```

While it runs, mez also answers for **`mez.local`** on the venue's
network, as on Windows (ADR-379), if the Mac's own Bonjour leaves it room:
not yet seen on a Mac. The Mac's own name always answers: System
Settings, **General**, **Sharing**, **Local hostname**, such as
`cafe-mac.local`, which a tablet opens as `http://cafe-mac.local:7777`.

**Keep it awake, and on.** A Mac asleep answers no till. On a desktop Mac,
System Settings, **Energy**: turn on **Prevent automatic sleeping when the
display is off** and **Start up automatically after a power failure**. A
MacBook sleeps when its lid is closed: leave it open and plugged in, and
under **Battery**, **Options**, turn on **Prevent automatic sleeping on
power adapter when the display is off**. The names differ a little from
one macOS to the next; in Terminal, `pmset -g` lists what is set.

**FileVault.** With FileVault on, a Mac turned on after a power cut waits
at a password screen before it starts anything, mez included: the tablets
wait until someone comes to type it (ADR-734). On a Mac that is the
venue's server, choose which matters more: mez back by itself after a
power cut (FileVault off, under System Settings, **Privacy & Security**,
**FileVault**), or a disk nobody can read who takes the Mac away
(FileVault on). Either way, a [backup](#backups) keeps the venue
elsewhere.

**At the Mac, in Terminal.** mez's commands are the binary inside the
app. Anyone may ask whether it is running:

```sh
/Applications/mez.app/Contents/MacOS/mez service status
```

Starting and stopping it take an administrator: `sudo
/Applications/mez.app/Contents/MacOS/mez service stop` (requests in
flight finish first), and `service start`. One stopped by hand is started
again at the Mac's next start. `sudo
/Applications/mez.app/Contents/MacOS/mez setup-link` prints the setup
link. Every command that opens the venue's database (`mez pair`, `mez
unlock`, `mez reset-pin`, `mez restore`, `mez go-back`) runs as the
account, as on Linux, so that what it writes stays mez's:

```sh
sudo -u _mez /Applications/mez.app/Contents/MacOS/mez reset-pin
```

They find the data by themselves: a binary inside mez.app keeps it in the
Library (ADR-733). Run as root instead, they can leave files in the data
folder that mez cannot then write. `mez version` is anyone's.

Settings the back office does not have go in
`/Library/Application Support/mez/config.toml` ([`running.md`](running.md)),
edited as the account (`sudo -u _mez nano "/Library/Application
Support/mez/config.toml"`) and read at mez's next start: stop it, then
start it. Not as flags to `mez service install`: the next package installs
the service again with none.

**Logs.** `/Library/Logs/mez/launchd.log` is what mez said before its own
log was open, and why it stopped, if it did: anyone may read it, in the
Console app too. mez's own log is `logs/mez.log` in the data folder, an
administrator's to read: `sudo tail -n 50 "/Library/Application
Support/mez/logs/mez.log"`.

**A backup to a folder** needs one the account can write, such as on a
disk plugged into the Mac:

```sh
sudo mkdir -p /Volumes/Backup/mez && sudo chown _mez:_mez /Volumes/Backup/mez
```

then set it under **Settings**, **Backup**. Whether macOS lets a daemon
write to a disk plugged into it, which its privacy settings may keep from
programs, is not yet seen. To restore: stop mez, `sudo -u _mez
/Applications/mez.app/Contents/MacOS/mez restore -from
/Volumes/Backup/mez`, then start it ([Backups](#getting-a-venue-back) has
the rest).

**Removing it**, in Terminal:

```sh
sudo /Applications/mez.app/Contents/Resources/uninstall.sh
```

It stops mez and takes it out of the Mac's start, the firewall's list and
Applications. The venue's data, the account `_mez` and the log are kept
unless you type **yes**, then **delete**; kept, it prints the commands
that remove them later, and opening the package again picks the venue up
where it stopped. Do not drag mez to the Bin (the Trash): the Mac goes
on trying to start a mez that is gone. If it was, open the package again, then remove
it as above.

**Without the package.** `mez_<version>_darwin_arm64` (`_amd64` on an Intel
Mac) runs in Terminal, for trying mez: its data goes in `./data` beside
where it was started, and it runs while that window is open. Downloaded by
a browser it is refused until it is let off:
`xattr -d com.apple.quarantine mez_<version>_darwin_arm64 && chmod +x
mez_<version>_darwin_arm64`. For a venue, use the package.

**What has been seen.** The package is made and installed on a GitHub
macOS runner (macOS 15, Apple silicon) at every CI run (ADR-737):
installed by `installer`, mez running as `_mez` and answering, killed and
started again by launchd, installed over itself with the data untouched,
removed with the data kept. Not yet seen: the package opened by a person
(Open Anyway, and the wizard in their browser), an Intel Mac, macOS 12 to
14, a receipt printed, a tablet reaching the Mac, `mez.local`, the Mac
after a power cut, and a backup to a disk plugged into it
([`KNOWN.md`](KNOWN.md)).

## Linux

Any 64-bit distribution with systemd. A Raspberry Pi 4 or 5 is enough for a
small venue, with `mez_<version>_linux_arm64`. It is the same program as on
Windows: one file, no database server, nothing else to install.

```sh
sudo useradd --system --home /var/lib/mez --create-home mez
sudo install -m 755 mez_<version>_linux_amd64 /usr/local/bin/mez
sudo install -m 644 build/mez.service /etc/systemd/system/mez.service
```

[`build/mez.service`](../build/mez.service) is the unit; a release has it
beside the binaries as `mez.service`. Before starting it,
open it and set `MEZ_TIMEZONE` to the venue's own: a server's clock is often
UTC, and the venue's day, its shift dates and its Z-reports follow this
setting. Then make the venue and start it:

```sh
sudo -u mez /usr/local/bin/mez setup -data-dir /var/lib/mez \
     -name "Filter Coffee House" -owner Priya -timezone Asia/Kolkata \
     -device-kind back_office -device-name "Office"
sudo systemctl daemon-reload
sudo systemctl enable --now mez
journalctl -u mez -f
```

The unit runs mez as its own user, keeps everything in `/var/lib/mez`
(closed to everyone else), starts it again if it falls over, and lets it
write nowhere else on the machine. Other settings (a relay, a payment
gateway) go one to a line as `MEZ_NAME=value` in `/etc/mez/mez.env`, which
the unit reads if it is there, so that an upgrade can replace the unit
without losing them.

Open port 7777 to the local network if a firewall is on (`sudo ufw allow from
192.168.0.0/16 to any port 7777`, adjusted to your network).

`mez pair`, `mez unlock` and the other commands run at the machine take the
same `-data-dir /var/lib/mez`, as the `mez` user: `sudo -u mez
/usr/local/bin/mez pair -data-dir /var/lib/mez -device-kind terminal`.
Without it they look in `./data`, find no database there, and say so.

Three things differ from Windows:

- **A backup to a folder needs the folder named in the unit.** mez may
  write only to its own directory. Make the folder, give it to the `mez`
  user, and allow it:

  ```sh
  sudo mkdir -p /mnt/backup/mez && sudo chown mez:mez /mnt/backup/mez
  sudo systemctl edit mez
  ```

  and in the editor that opens:

  ```ini
  [Service]
  ReadWritePaths=/mnt/backup/mez
  ```

  then `sudo systemctl restart mez`, and set the folder under **Settings**,
  **Backup**. Without it the Backup section says "Not backing up" and the
  reason says the file system is read-only. A backup to a bucket needs none
  of this.
- **A changed backup destination takes effect at the next restart.** The
  first time a backup is turned on it starts at once. Changing it to
  somewhere else, or turning it off, is saved and waits for
  `sudo systemctl restart mez`; the Backup section says so until then.
- **Run `mez restore` as the `mez` user**, with the service stopped, so
  that what it writes belongs to the service:

  ```sh
  sudo systemctl stop mez
  sudo -u mez /usr/local/bin/mez restore -from /mnt/backup/mez -data-dir /var/lib/mez
  sudo systemctl start mez
  ```

  [Backups](#getting-a-venue-back) has the rest.

This was run on 2026-10-07 under systemd 252 on Debian 12: the unit starts
mez, starts it again after it is killed, and stops it in well under a
second; a backup to a folder is refused without `ReadWritePaths` and works
with it; and a venue was restored from that folder by the commands above.

## Docker

mez's image is `ghcr.io/mez-pos/mez:<version>`: about 60 MB, for amd64
and arm64, with nothing in it but the binary. It runs as an unprivileged
user and keeps the venue in a volume, `mez-data`. Each release carries a
`docker-compose.yml` that names its own image and runs as downloaded
(ADR-740).

**1. Put the release's `docker-compose.yml` in a folder of its own**, the
venue's for as long as it runs here: say `mez`. Edit `MEZ_TIMEZONE` in it
first: a container's clock is UTC, and the venue's day, shift dates and
Z-reports follow this setting. Then set `MEZ_LAN_URL`, the address the
venue's tablets open mez at ([below](#the-address-tablets-open)).

**2. Start it**, in that folder:

```sh
docker compose up -d
```

It pulls the release's image and starts mez, and Docker starts it again
whenever Docker starts (`restart: unless-stopped`). If it says
`unauthorized` or `denied`, the image is not public yet: a release is a
draft until it is published, and its image starts private.

**3. Set the venue up.** In the same folder:

```sh
docker compose exec mez /mez setup-link
```

prints the **setup link**, `http://localhost:7777/setup#token=...`. Open
it in a browser on the same computer, and the setup wizard makes the
venue, as the installer's does on Windows. The image says it is a
container (`MEZ_CONTAINER=true`), and there the wizard takes any browser
that holds the link, since none reaches mez at the container's own
loopback (ADR-739). Open it on this computer and not on a tablet: the
link, then the owner's PIN and the first pairing code, would cross the
wifi in plain HTTP. The link works until the venue is made. It says port
7777, the container's own: publish another port and change the link to
match. A browser without the link, a tablet before the venue is made
among them, is told the command. In Git Bash on Windows write `//mez`:
Git Bash turns `/mez` into a Windows path and Docker finds nothing there.

Or make the venue in a terminal, with no browser, before the first `up`:

```sh
docker compose run --rm mez setup \
       -name "Filter Coffee House" -owner Priya -timezone Asia/Kolkata \
       -device-kind back_office -device-name "Office"
```

| Task | Command, in the compose file's folder |
|---|---|
| Logs | `docker compose logs -f mez` |
| Stop | `docker compose stop` |
| Health | `curl http://localhost:7777/api/v1/health` |
| Printer test | `docker compose run --rm mez --test-print 192.168.1.50` |
| Another pairing code | `docker compose exec mez /mez pair -device-kind terminal` |

#### The address tablets open

In a container mez sees only the container's own address, on Docker's
network (`172.17.0.2`, say), which no tablet reaches, and nothing on the
venue's network answers for `mez.local`. So it is told the address: in the
compose file, take the `#` off the `MEZ_LAN_URL` line and give this
computer's address on the venue's network with the port the file
publishes, `http://192.168.1.20:7777`. Pair a device and its QR codes, the
wizard's last step and the tables' codes on the Wi-Fi then give that
address (ADR-741). Without it they give none: they say to open this
computer's address on the tablet, and how to set it. After changing it,
`docker compose up -d` again starts mez with it, and Docker's log says
which address mez was given.

To find the address:

- **a Mac**: System Settings, Wi-Fi (or Network), **Details** beside the
  network, the IP address; or `ipconfig getifaddr en0` in Terminal (`en1`
  on some Macs).
- **Windows**: `ipconfig` in a terminal, the IPv4 Address of the Wi-Fi or
  Ethernet adapter.
- **Linux**: `hostname -I`, the first address.

An address the router hands out can change, and the tablets then lose
mez. Reserve it for this computer in the router's settings (a DHCP
reservation). On a Mac its own name can stand in for the number,
`http://<name>.local:7777` (System Settings, General, Sharing, Local
hostname), and follows it to a new address; but an Android tablet before
Android 12 cannot open it, and the tables' codes on the Wi-Fi are drawn
from it too, which many guests' Android phones cannot open. Where guests
order on the Wi-Fi, give the number. `localhost` and `127.0.0.1` are
refused: on a tablet they mean the tablet.

The venue is in the volume `mez-data`, named so whatever folder the file
is in: it survives `down`, a new image and an upgrade. `docker compose
down -v` in the folder that made it deletes it, venue and all, and
`docker volume rm mez-data` does from anywhere.

**To upgrade**, back up first ([Upgrading](#upgrading)), then put the
newer release's `docker-compose.yml` in place of the old one, in the same
folder, with your edits made again (the time zone, the address, a relay,
a backup's folder), and `docker compose up -d`. Saved in another folder it
finds the same venue all the same, and compose warns that the volume "was
created for project" the first folder's.

**A venue made by an older compose file**, one that built from source
(before ADR-740), is in a volume named after its folder,
`build_mez-data` from a clone: `docker volume ls` lists it. Copy it into
`mez-data` once, with the old container stopped (`docker ps` names it):

```sh
docker stop build-mez-1
docker run --rm -v build_mez-data:/from -v mez-data:/to alpine cp -a /from/. /to/
```

then start the new file as above. The old volume is left as it was.
Compose then warns once that `mez-data` was not made by it, since the
copy made it: that is all right.

**Docker Desktop on a Mac** (or on Windows) runs mez in a Linux virtual
machine, and is not the Mac's own package ([macOS](#macos)):

- mez starts when Docker Desktop does, and Docker Desktop is an
  application of the person signed in. Turn on its setting to start
  when you sign in (Docker Desktop's Settings, General). After a restart
  or a power cut mez is back only once someone has signed in to the Mac;
  the package's mez starts before anyone does. Keep the Mac awake as
  [macOS](#macos) says.
- The till is `http://localhost:7777` in the Mac's browser. Tablets open
  the Mac's own address on the network, port 7777: Docker Desktop
  publishes the port on the Mac. If the Mac's firewall is on, allow
  Docker's incoming connections when it asks.
- Set `MEZ_LAN_URL` to the Mac's address, or its `<name>.local` name
  ([above](#the-address-tablets-open)): from a container nothing answers
  for `mez.local`.
- A printer on the network is usually reached from the container; if it
  is not, run mez from the package instead.

For a Mac at a venue the package is the way that starts with the Mac.
Docker suits a Mac that already runs it, and a Linux server.

This was walked on 2026-12-06 in Docker Desktop on Windows: the release's
file as `build/release.sh compose` writes it, `up -d` in a folder of its
own, the link, the wizard to the printer step, and a newer release's file
from another folder finding the same venue. Not yet on a Mac, nor with
the image pulled from `ghcr.io`, which is private until the owner makes
it public: the walk ran a local build tagged as the release's image.

**Without compose:**

```sh
docker volume create mez-data
docker run -d --name mez --restart unless-stopped --stop-timeout 20 -p 7777:7777 \
       -e MEZ_TIMEZONE=Asia/Kolkata -e MEZ_LAN_URL=http://192.168.1.20:7777 \
       -v mez-data:/data ghcr.io/mez-pos/mez:<version>
docker exec mez /mez setup-link
```

**From source**, in a clone: the same file, and a second that builds the
image in place of the release's (`build/docker-compose.source.yml`):

```sh
docker compose -f build/docker-compose.yml -f build/docker-compose.source.yml up -d --build
docker compose -f build/docker-compose.yml -f build/docker-compose.source.yml exec mez /mez setup-link
```

or `docker build -f build/Dockerfile -t mez .`, and the `docker run` lines
above with `mez` for the image. The repository's file alone names
`ghcr.io/mez-pos/mez:unreleased`, which is no image: a release writes its
version there.

Printers are reached from inside the container over the ordinary network, so
the host must be able to reach them on port 9100. On Docker Desktop for
Windows and macOS, a printer on the LAN usually works; if it does not, run the
container on a Linux host.

### Backups in Docker

A backup to a **bucket** needs nothing but the settings: turn it on under
**Settings**, **Backup**.

A backup to a **folder** needs the folder mounted into the container. The
image has `/backup` for it. In the compose file, uncomment one of the two
lines under "A backup to a folder":

- a folder of the host's on another disk (`/mnt/usb/mez-backup:/backup`),
  made writable by user 65532, which is who mez runs as in the container:
  `sudo chown 65532:65532 /mnt/usb/mez-backup`;
- or a named volume (`mez-backup:/backup`), which is on the same disk as
  the venue and so protects against a mistake and not against the disk:
  uncomment its two lines at the end of the file too.

Then `docker compose up -d` again, and under **Settings**, **Backup**
choose **A folder** and enter `/backup`.

As on any Linux, the first time a backup is turned on it starts at once,
and a destination changed after that takes effect at the next
`docker compose restart mez`.

To get a venue back, stop the container and run `restore` with the new
volume and the backup both mounted, with the image of the release the
venue runs, in the compose file's folder:

```sh
docker compose stop
docker run --rm -v mez-data:/data -v /mnt/usb/mez-backup:/backup ghcr.io/mez-pos/mez:<version> restore -from /backup
docker compose up -d
```

`mez-data` must have no venue in it: on a new machine it does not, and on
one that has, restore into a new volume (say `mez-data-2`, in the `-v`
above) and change the line `name: mez-data` at the end of the compose file
to that name. Change only that line: the key above it and the service's
`mez-data:/data` stay as they are.
From a bucket, pass the bucket's flags and `-e
MEZ_RESTORE_SECRET_ACCESS_KEY=...` in place of the mount.
[Backups](#getting-a-venue-back) has the rest.

This was run on 2026-10-07 with Docker 29 on Linux: the image built, a venue
was set up in it, it backed up to a named volume mounted at `/backup`,
stopped in half a second, was restored into a new volume by the command
above, and started as the venue it had been.

## On a domain with HTTPS

Read [Choose where it runs](#choose-where-it-runs) first: a mez on a cloud
server stops selling when the venue's internet drops, and cannot reach the
venue's printers. A domain also suits a mez that *is* at the venue, reached
from home over a VPN or tunnel.

Run mez on `127.0.0.1:7777` (`-listen-addr 127.0.0.1:7777`, or the Docker
port mapping `"127.0.0.1:7777:7777"`) so that only the proxy can reach it, and
put a reverse proxy in front that terminates HTTPS. The proxy must:

- pass the `Host` header through unchanged: the live stream refuses a
  WebSocket whose origin differs from the host it was asked for;
- upgrade WebSocket connections on `/api/v1/stream`;
- not time out an idle WebSocket in under a minute (mez pings every 20 s).

Behind a proxy, mez cannot tell a request from the internet from one on
the venue's network: both arrive from the proxy. What it tells the
venue's network alone (ADR-703) then goes to anyone: health's `venue`,
`started_at` and `uptime_seconds`, and the tablet app's version at
`/api/v1/app` and `/app/mez.apk`. A tablet pairs on the venue's network,
not through the domain, so a proxy on the internet may refuse `/app/`
and `/api/v1/app` outright, and keep `/api/v1/health` to the addresses
of whatever watches it.

**Caddy** does all three by default and fetches the certificate itself.
`/etc/caddy/Caddyfile`:

```
pos.example.com {
    reverse_proxy 127.0.0.1:7777
}
```

**nginx**, with a certificate from certbot:

```nginx
server {
    listen 443 ssl;
    server_name pos.example.com;

    ssl_certificate     /etc/letsencrypt/live/pos.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/pos.example.com/privkey.pem;

    client_max_body_size 10m;   # menu photos

    location / {
        proxy_pass http://127.0.0.1:7777;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $connection_upgrade;
        proxy_read_timeout 120s;
    }
}

map $http_upgrade $connection_upgrade {
    default upgrade;
    ''      close;
}

server {
    listen 80;
    server_name pos.example.com;
    return 301 https://$host$request_uri;
}
```

Point the domain's DNS `A` record at the server, then open
`https://pos.example.com/backoffice`.

**What protects it.** Everything but pairing, the health check, menu
photos, the setup wizard (which answers only to `localhost`) and the guest
pages under `/order` needs a paired device's token (the live stream
included), and pairing codes
are issued only by a signed-in manager, expire in ten minutes, and are rate
limited. Five wrong PINs in fifteen minutes lock a person for the rest of
that time, and the third such lock in a day holds until a manager clears it
under **Staff** (or `mez unlock` at the machine). That is
designed for a venue's own network. On the open internet, also:

- always serve HTTPS, never plain HTTP;
- revoke any device you no longer use, under **Devices**;
- give staff PINs of six or more digits;
- keep the server's OS updated, and expose only ports 80 and 443.

## mez Cloud, or your own relay

Everything at the venue works with nothing but the venue's own computer:
the till, the kitchen screen, printing, invoices, the back office on the
venue's network. Three things need a server that is always on and has an
address on the internet: guests ordering from their phones, the back
office from away, and a backup that is not in the building. There are two
ways to get them, and mez is the same program either way. Nothing in it
checks a licence.

| | mez Cloud | Your own relay |
|---|---|---|
| What you do | Type one code, once | Run a small server, or use one someone runs; three settings |
| Guests order from their phones | Yes | Yes |
| The back office from away | Yes, signed in by your mez Cloud account | Yes, with a key that allows it and a PIN |
| Backup away from the venue | Kept by mez Cloud, set by the code | To a folder or a bucket of your own |
| A computer that died | Back by your phone number: [The PC died](#the-pc-died) | From your own backup: [Getting a venue back](#getting-a-venue-back) |
| Costs | A subscription, after a free trial | The server, and your time |

**mez Cloud is not taking venues yet.** The venue's side of it is built
and is what this section describes; the service is being built. Your own
relay works today.

### With mez Cloud: the code

You make a mez Cloud account with your phone number, add your venue to it,
and it shows a **pairing code** under that venue: eight letters and
digits, with no 0, O, 1 or I. It works once, for an hour.

Type it at the venue, in either place:

- **In the setup wizard**, at its fifth step, **mez Cloud**. The step can
  be skipped and done later.
- **In the back office**, under **Devices**, at the foot of the card
  **Back office from anywhere**: **Connect to mez Cloud**. Only someone
  who can change the venue's settings can.

The computer needs the internet for that minute. It says "Connecting, and
starting the backup", which can take up to twenty seconds, and then that
the venue is paired to your account. Nothing is restarted, unless it says
"Restart mez to finish".

### What pairing does

- **Guests can order from their phones**, at the address mez Cloud gave
  the venue. Print the table codes from the **Floor plan**, as in
  [Guests ordering from their phones](#guests-ordering-from-their-phones),
  step 5. Steps 1 to 3 there are what the code has done for you.
- **The back office opens from away**, for you, by signing in to your mez
  Cloud account. No PIN is typed from away. Under **People** there is now
  a person named for the account, and under **Devices** a device called
  "mez Cloud": see [The back office from
  anywhere](#the-back-office-from-anywhere) for what they are.
- **A backup is kept with mez Cloud**, sent every half minute. If the
  venue already backed up to a folder or a bucket of its own, that is
  left where it was, mez Cloud has no copy, and the screen says so: to
  move it, turn the backup off under **Settings**, **Backup** and pair
  again.
- **A file, `cloud.json`, is written beside the database.** It holds the
  venue's key to the relay. It is not in the backup, and it is not
  needed to get the venue back.

A venue that has a relay written in its settings file (`relay_url`) goes
on using that one, whole, and takes nothing from the pairing; its log says
so when it starts. Remove `relay_url`, `relay_key` and `public_url` from
the file to use mez Cloud's.

### Where it stands

Under **Devices**, the card **Ordering from phones** says in one line
where the venue stands:

| The line | What it means |
|---|---|
| "Cloud: free trial until 10 Jan 2027." | Ninety days from the day the venue was first paired. Once for a venue: pairing again does not start another |
| "Cloud: paid until 12 Nov 2026." | Paid, to that day |
| "Cloud: payment failed, 5 days left." or "Cloud: the free trial has ended, 5 days left." | The day paid to has passed. Everything still works for seven days from it |
| "Cloud: cancelled. Carried until 12 Nov 2026." | You cancelled. It works to the day already paid for, with no seven days after |
| "Cloud: stopped. It was paid until 12 Nov 2026." | The seven days are over. See below |

### What stops when the subscription lapses, and what never does

**Never stops**, paid or not, paired or not:

- The till: orders, the kitchen screen, payments, invoices, printing, the
  cash drawer, shifts and the Z-report.
- The back office on the venue's own network, and every till, tablet and
  kitchen screen paired there.
- Everything the venue has ever sold, in the database on its computer,
  and the day's files and exports made from it.
- A backup to a folder or a bucket of your own, `mez restore` and `mez
  mirror` from it.

**Stops** when the line says "Cloud: stopped":

- **Guests ordering from their phones.** A guest who scans a table's code
  sees "Ordering is offline ... Please order at the counter".
- **The back office from away.**
- **The backup to mez Cloud.** Nothing new is taken. **The venue then has
  no backup at all**, unless you set one: **Settings**, **Backup**, a
  folder on another disk. Do that the day the line changes.
- What mez Cloud holds, the backup as it last was, is kept for **thirty
  days** more. In them the venue can still be brought back from it and
  read from away as of that last backup. After them it is deleted.

**Coming back** needs nothing done at the venue. Once a payment is made,
mez, which asks every minute, is carried again within a minute or so: the
same address, the same table codes, the same pairing. The backup begins
again with it. A venue that comes back after its thirty days starts a new
backup from nothing, with no second free trial.

Each venue is paid for by itself. A second outlet is a second venue under
the same account, with its own code.

### With your own relay

The relay is in this repository and is as open as the rest:
[`build/relay/README.md`](../build/relay/README.md) sets one up on a small
server with a domain. Then:

- [Guests ordering from their phones](#guests-ordering-from-their-phones)
  for the three settings.
- [The back office from anywhere](#the-back-office-from-anywhere) for a
  key that allows it.
- [Backups](#backups) for a folder or a bucket, and
  [`mez mirror`](#reading-a-backup-without-restoring-it) to read the back
  office from a backup when the venue's computer is off.

Whoever runs the relay says which venues it carries and until when, in a
file (`RELAY_ENTITLEMENTS`, in the relay's README). A venue past its date
is told on the same card that the relay is not carrying it, and comes
back by itself when the file says it is.

## Guests ordering from their phones

A guest scans the code on their table, sees the menu on their own phone,
and orders; the order arrives at the till as a request for staff to accept.
The phone has to be able to reach the server, and the server is in the
building with no address on the internet. A **relay** gives it one: mez
dials out to the relay and holds the connection open, and the relay passes
each guest's request down it. Nothing at the venue is opened to the
internet, and no port is forwarded on the router.

It is optional. Without it mez calls nothing on the internet, and guests
order at the counter.

A venue paired to mez Cloud has all of this from its pairing code: [mez
Cloud, or your own relay](#mez-cloud-or-your-own-relay). Go to step 4.
The steps below are for a relay of your own.

**1. Get an address and a key.** From whoever runs the relay, or run one
yourself ([`build/relay/README.md`](../build/relay/README.md): one small
server and a domain). You are given:

- the relay's address, such as `https://relay.example.com`;
- a key for your venue, which begins `mzr_`. It is a secret: anyone holding
  it can answer guests in your venue's name;
- the address guests reach your venue at, such as
  `https://my-cafe.example.com`.

**2. Give mez three settings.**

| Setting | Value | For |
|---|---|---|
| `relay_url` | The relay's address, with nothing after the host | Where mez dials |
| `relay_key` | The key | Who mez says it is |
| `public_url` | The address guests reach your venue at | What is drawn into each table's code |

All three are needed. Without `public_url` the link comes up but no code
can be printed: the back office says "The venue has not said where guests
reach it."

Where they go ([`running.md`](running.md#changing-the-port-and-everything-else)
has every way):

- **Windows, installed**: a file `C:\Program Files\mez\config.toml`, made
  in an editor opened as administrator:

  ```toml
  relay_url  = "https://relay.example.com"
  relay_key  = "mzr_my-cafe...."
  public_url = "https://my-cafe.example.com"
  ```

  mez restricts that file to administrators and its own account each
  time it starts; between writing the file and the next start, any account
  on the computer can read it, the key with it. Restart the service after
  editing it.
- **Linux, under systemd**: in `/etc/mez/mez.env`, readable only by root
  (`sudo mkdir -p /etc/mez && sudo install -m 600 /dev/null
  /etc/mez/mez.env` first):

  ```
  MEZ_RELAY_URL=https://relay.example.com
  MEZ_RELAY_KEY=mzr_my-cafe....
  MEZ_PUBLIC_URL=https://my-cafe.example.com
  ```

- **Docker**: the same three names under `environment:` in the compose
  file, where they wait commented out.

**3. Restart mez**, since settings are read when it starts: `mez service
stop` and `start`, `sudo systemctl restart mez`, or `docker compose up -d`.
A setting that cannot be right stops mez from starting, and it says which.

**4. Check it.** In the back office, **Devices**, **Ordering from phones**
should say "Guests can order from their phones. Connected since ...". Then
open the address guests use on a phone that is **not** on the venue's
Wi-Fi.

**5. Print the codes.** In the back office, on the **Floor plan**, each
table has a code and there is a sheet of all of them to print and cut up.
A code holds the address, so changing `public_url` later means printing
them again.

What to know before relying on it:

- **It needs the internet, and only it does.** When the venue's internet or
  the relay is down, a guest sees "Ordering is offline ... Please order at
  the counter", and the counter goes on as before.
  [`troubleshooting.md`](troubleshooting.md#guests-cannot-order-from-their-phones)
  has what each state means and what to do.
- **Whoever runs the relay can see what passes through it**: what guests
  order, and from which table. It keeps none of it, but the guest's secure
  connection ends at the relay and a second one carries it on to you. Use a
  relay run by someone you would trust with that, or your own.
- **One computer per key.** A second mez started with the same key takes
  the guests from the first.
- **A relay allows each venue 1200 requests a minute** unless its operator
  raised it, which a full room of phones can pass (ADR-246). Guests past
  the limit are asked to try again.
- **Taking payment from guests' phones** is a further setting, a payment
  gateway's keys: see `gateway` in
  [`running.md`](running.md#changing-the-port-and-everything-else). The
  gateway reports back to `public_url`, so it needs the relay up too.

## The back office from anywhere

The owner opens the back office in a browser on their own phone, tablet or
computer, away from the venue: at home, before opening, to change a price
or look at yesterday. It is the same back office on each: on a computer
with its sidebar, on a phone with the sections behind a menu button. It
goes through the same relay that carries guests' orders, so nothing more is
opened at the venue. It is off until you turn it on.

**What can be done from away, and what cannot.** The menu and its prices,
stock and recipes, the floor plan and its table codes, staff and their
PINs, the reports and the day's files, the audit, and the receipt, tax and
venue settings: all as at the venue. Nothing that takes money or works the
room: no orders, payments, voids or refunds, no closing the day or pooling
tips, no printing, no printers, no kitchen. Three settings are read and not
changed: where payments go, where the backup goes, and how invoices are
numbered. A new device is paired with a code made at the venue. The back
office says "Away from the venue" at the top while it is used this way, and
leaves out what it cannot do there.

**Who gets in.** A device paired as a **Back office**, and on it someone
who manages the venue: the owner, a manager. A cashier's or a waiter's PIN
is refused from away even when it is right, and a till's or a kitchen
display's pairing opens nothing from outside the building.

**Signing in from away is stricter than at the venue.** Three wrong PINs
from away, with no right one from away between them, lock that person
everywhere, at the till too, and the lock does not lift by itself. Someone
else who manages staff clears it at the venue (**People**, the person,
**Unlock**), which cannot be done from away; a venue with nobody else runs
`mez unlock` on its computer ([`running.md`](running.md)). Wrong PINs at
the venue and from away are counted apart, so a fumble at the till does not
bring this closer. A sign-in from away lasts twelve hours and then asks for
the PIN again, and a sign-in made at the venue is not carried home: the
same computer opened from away asks again. If someone is locked this way
and it was not them, a paired phone is in the wrong hands: revoke it
(below) before clearing the lock.

**1. Get a key that allows it.** The relay's operator issues one
([`build/relay/README.md`](../build/relay/README.md): `relay issue-key
my-cafe --remote`). It reads `mzr_my-cafe.<id>.remote.<...>`. The key you
have for guests' orders does not allow it, and cannot be changed into one.
The new key replaces it and does both jobs.

**2. Turn it on.** With the relay's three settings
([above](#guests-ordering-from-their-phones)), two things change:

```toml
relay_url  = "https://relay.example.com"
relay_key  = "mzr_my-cafe.....remote...."
public_url = "https://my-cafe.example.com"
remote_backoffice = true
```

or `MEZ_REMOTE_BACKOFFICE=true` with the new `MEZ_RELAY_KEY` in
`/etc/mez/mez.env` or the compose file. Only `true` and `false`
are taken. Restart mez. It does not start with `remote_backoffice` on and
no relay, or on a key that does not allow it, and says which.

**3. Make a code, at the venue.** In the back office, **Devices**, the card
**Back office from anywhere** now shows the address,
`https://my-cafe.example.com/backoffice/`. **Pair a device**, name it
("Priya's phone"), choose **Back office**, **Make a code**. The code lasts
ten minutes and works once.

**4. Open the address on the phone or the computer**, on mobile data or
any network. Enter the code, then sign in with your PIN. It stays paired:
from then on it is the address and the PIN. Each phone and each computer is
paired once, with a code of its own.

**A lost or sold phone:** **Devices**, its row, **Revoke**. That works from
away as well as at the venue. To stop all of it, set `remote_backoffice =
false` and restart, or have the relay's operator revoke the key.

**A venue paired to mez Cloud** (**Devices**, **Connect to mez Cloud**)
needs none of the four steps, and its owner types no PIN from away: they
sign in to their mez Cloud account, and mez Cloud vouches for them to the
venue. Pairing adds two things you will see, and neither is a mistake:

- **A person named for the account, under People.** They are who the
  account's owner is at the venue when they come in from mez Cloud. They
  have the owner's role and no PIN, and cannot be given one, here or with
  `mez reset-pin`: at a till the owner signs in as themselves, with their
  own PIN. They are not on the sign-in tiles.
- **A device called "mez Cloud", under Devices.** It is what those
  sign-ins are counted as coming from. Nobody holds it.

What can be done from away is the same list as above, and so is everything
under "What to know" below. A sign-in lasts twelve hours.

**To shut mez Cloud's sign-in and stay paired**, so guests still order and
the backup still goes: **Devices**, the "mez Cloud" row, **Revoke**. Anyone
signed in that way is out at once. Deactivating the person under People
does the same. Pairing again, at the venue, puts both back.

**If mez Cloud says the venue's clock is wrong**, it is: what mez Cloud
signs is good for five minutes, and a venue computer more than a few
minutes fast or slow refuses it. Set the computer to take its time from
the internet.

The log marks these requests `via=relay by=cloud`.

What to know before relying on it:

- **The relay must give the venue a hostname of its own**
  (`https://my-cafe.example.com`, a relay run with `RELAY_VENUE_DOMAIN`).
  On a relay that reaches venues by path (`.../v/my-cafe/`) the back office
  does not open, and the card shows no address.
- **Nothing moves by itself.** At the venue a screen updates as things
  happen. From away it shows what it last read, and reads again when you
  come back to the tab or reload.
- **Whoever runs the relay can see what passes through it**, as with
  guests' orders, and here that includes your PIN as you type it and
  everything you read. Use a relay run by someone you would trust with the
  till, or your own.
- **It needs the venue's computer on and its internet up.** With either
  down the address answers "Ordering is offline", which is the relay's one
  page for a venue it cannot reach.
- **A relay counts requests from one address**, 120 a minute unless its
  operator raised it (`RELAY_IP_PER_MINUTE`). The limit is set for guests,
  and someone moving quickly between the back office's screens can pass
  it: a screen then says to try again in a few seconds, in the words
  written for guests ("A lot of people are ordering at once").
- **The log says which requests came from away**: each has `via=relay`
  ([`running.md`](running.md)).

## Backups

mez keeps a second copy of the venue somewhere other than the venue's
computer, and keeps it up to date by itself: every half minute it sends
what has changed since the last time. It is off until you say where the
copy should go.

### Turn it on

Sign in to the back office as the owner and open **Settings**, then
**Backup**. Choose where the backup goes:

- **A folder.** Written in full, like `D:\mez-backup` or
  `\\nas\backups\cafe`. Use another disk, a USB drive or a network share.
  A folder on the same disk as mez is lost with that disk.
- **A bucket.** Amazon S3, Cloudflare R2, or anything else that speaks S3.
  You need the bucket's name, an access key ID and its secret, and either
  the region (Amazon) or the service's address (everyone else; for R2,
  `https://<account>.r2.cloudflarestorage.com`).

When you press **Save**, mez tries the place first. It writes a small note
there (`mez-backup.txt`) and keeps the setting only if it could, so a
mistyped folder or a wrong key is found out now, by you, and not on the day
the backup is needed. This can take up to ten seconds; **Back up now**
waits up to thirty.

The card above it says how the backup is doing: **Backing up**, with the
time everything was last there, or **Not backing up**, with the reason.
While it is not backing up the venue keeps selling, and what was sold is
copied when the destination comes back.

On Windows a new destination takes effect at once. On Linux and in Docker
a destination changed while a backup is already running takes effect when
mez is next restarted, and the screen says so.

### What is backed up

- The database: every order, payment, invoice, shift, the menu, the staff
  and the settings.
- The menu's photos.

Not backed up: the logs, `config.toml`, and `backup.json` itself (which
holds the bucket's secret). Keep a note of your payment gateway's keys and
of where the backup goes, somewhere other than the venue's computer.

A restore can go back up to a week: mez keeps a whole copy from each night
for seven days, and the changes in between.

### What to know before you rely on it

- **What a dead computer loses is the last half minute.** The backup
  sends what changed every 30 seconds, so if the disk fails, what was
  sold since the last sending is not in the backup: at most half a
  minute of orders. A bill printed in that half minute is then the only
  record of its sale, and after a restore its invoice number is given
  again to the next sale, because numbering carries on from what the
  backup holds: if a customer shows you such a bill, keep a copy and
  tell your accountant. Stopping mez properly, or shutting the computer
  down, sends everything first and loses nothing. **Back up now** on the Backup
  screen sends at once.
- **The half minute can be changed**, by whoever runs the computer, with
  `backup_sync_interval` in the settings file or
  `MEZ_BACKUP_SYNC_INTERVAL` ([`running.md`](running.md)): from `5s` to
  `10m`, written with its unit. Shorter loses less and asks more of the
  destination. That matters for a bucket, which bills each request: at
  30 seconds a busy cafe makes about 80,000 billed requests a month, a
  few rupees on Cloudflare R2; at 5 seconds, about four times that. A
  folder costs nothing either way, and `5s` is a fair setting for one.
- **A bucket needs the internet when mez starts.** If mez is started with
  no internet, nothing is copied until the bucket first answers, and the
  sales made in that time are sent together when it does. If the
  computer's disk fails before then, those sales are gone. A connection
  that drops after mez has started loses nothing: the changes wait on the
  computer and go when it returns. A folder has no such gap. If your
  internet is unreliable, back up to a folder.
- **A USB drive swapped for another** is noticed within a minute and
  filled from scratch, whether or not anything was sold in that minute
  (ADR-751). A bucket that was emptied is noticed within five. On Linux
  and in Docker, restart mez after swapping.
- **On Linux and in Docker**, a folder has to be made reachable first:
  see [Linux](#linux) and [Backups in Docker](#backups-in-docker).
- **Look at the Backup section now and then.** A backup that has been
  failing for a month is not a backup. The status is on that screen and
  nowhere else yet.
- The destination has a folder `db/` with one folder inside it for each
  unbroken run of backing up, and `photos/`. Do not edit, rename or delete
  anything in them by hand. mez removes its own old runs a week after they
  were replaced.
- If the computer has `AWS_*` environment variables set for some other
  program, they can change where a bucket backup goes. Unset them for mez.

### Getting a venue back

You need the destination (the folder, or the bucket and its key) and a
computer with mez on it and **no venue yet** in its data directory. On a
new computer, install mez and leave the setup wizard unfinished: a new
install that has no venue in it is moved aside by the restore, and one
that has a venue is never touched.

1. Stop mez if it is running. On Windows, in an administrator terminal:
   `mez service stop`. With systemd: `sudo systemctl stop mez`.
2. See what is there:

   ```sh
   mez restore -from D:\mez-backup -list
   ```

3. Restore it:

   ```sh
   mez restore -from D:\mez-backup
   ```

   From a bucket, the secret is read from the environment so that it is
   not left in the terminal's history:

   ```sh
   # PowerShell
   $env:MEZ_RESTORE_SECRET_ACCESS_KEY = "the secret"
   mez restore -bucket corner-cafe -endpoint https://ACCOUNT.r2.cloudflarestorage.com -access-key-id KEY

   # Linux
   MEZ_RESTORE_SECRET_ACCESS_KEY='the secret' mez restore -bucket corner-cafe -region ap-south-1 -access-key-id KEY
   ```

   It restores the database, checks it, restores the photos, tells you
   whose venue it is and what its last invoice was, and starts new invoice
   and credit-note series:

   ```
   Restoring from D:\mez-backup
     The backup begun 27 Nov 2026, 2:20 PM, last written 27 Nov 2026, 5:50 PM
     The database is restored and checked: C:\ProgramData\mez\mez.db
     1 menu photos restored.
     Corner Cafe: 59 invoices, the last INV/26-27/000059, issued 27 Nov 2026, 5:49 PM.

   Corner Cafe: new series start now, so that the numbers of bills printed before the failure are not issued again.
     Invoices: the last in the backup is INV/26-27/000059; the next is INV2/26-27/000001.
     Credit notes: the last in the backup is CN/26-27/000002; the next is CN2/26-27/000001.
   ```

4. Start mez. Sign in and check the last invoices are the ones you expect
   before selling on it. A backup runs up to half a minute behind, so bills
   printed in that time are on paper and not in mez: the next invoice is the first
   of a new series (`INV2`), and no number already on a guest's bill is
   issued again. Give those paper bills to your accountant; the back office
   says so until you have read it, and the new prefix can be changed under
   **Settings**, **Tax and numbering** before the first sale. Print jobs
   that had not printed in the backup wait on the till's print queue as
   **Held**, in case they had: **Retry** prints one again headed REPEAT,
   **Cancel** lets it go.
5. Turn the backup on again under **Settings**, **Backup**. A restored
   venue does not back up until you do, in case it is a copy made to look
   back at while the venue still trades. The page offers the folder or
   bucket it was restored from, kept by `mez restore` with the bucket's
   key, so **Back up there again** is one press with nothing typed: take
   it if the computer the backup came from is not selling on it. If it
   is, choose a different folder or bucket. The dashboard says "Backups
   are off since the restore" until one is saved. A restored venue begins
   a backup of its own beside the one it came from, which is left as it
   was.

`mez restore` never writes over a venue. If there is a database in the way
it stops and says so; move the data directory aside first if you mean to
replace it.

When it refuses, it says why in a line, and what to do. A folder that is
not there is said as that, and a drive letter that is not on the computer
as a drive to plug in. Named a level above or below the backup (`D:\` for
`D:\mez-backup`, or `D:\mez-backup\db`), it says where the backup is and
the command that restores from it. A backup with a damaged file is
refused whole and nothing is restored: the other backups at the
destination are listed, with the command that restores the newest of
them, which holds what was sold until it was last written.

Tills and tablets that were paired stay paired, if the new computer has the
same address as the old one: see [what the tablets
do](#what-the-tablets-do) below. Otherwise pair them again.

To restore into somewhere other than the default data directory, add
`-data-dir`. To restore an older run than the newest, take its name from
`-list` and add `-generation NAME`. A bucket kept under a folder other than
`mez` takes `-path`, and a saved `backup.json` can be handed over whole
with `-config` instead of typing the destination again.

### The PC died

For a venue that was **paired to mez Cloud** and backed up there. The old
computer is gone, or will not start. You do not need it, its disk, a key or
a file: the venue comes back by your phone number and a code sent to it.

A venue that backed up to a folder or a bucket of its own is brought back
as in [Getting a venue back](#getting-a-venue-back) above. If you paired to
mez Cloud while a backup of your own was already set, mez kept yours and
mez Cloud has none: step 5 will say so.

You need:

- **The phone your mez Cloud account is under**, in your hand, able to get
  a WhatsApp message or an SMS.
- **The internet**, at the new computer, for these ten minutes.
- **A computer with no venue on it.** mez never brings a venue back over
  another.

1. **Install mez on the new computer** ([Windows](#windows)). The
   installer ends by opening the setup wizard in a browser. If you closed
   it, run `mez setup-link` and open the link it prints, on that computer.
2. On the wizard's first page, press **I had mez before**. Do not fill in
   the venue's name: that makes a new, empty venue.
3. **Type your account's phone number**, starting with `+` and the country
   code (`+91 98765 43210`), and press **Send the code**.
4. **Type the six digits** that arrive on that phone and press
   **Continue**. A code works once, for a few minutes; **Send another
   code** if it ran out.
5. **Choose your venue.** It is listed with the time of its last backup:
   that is the moment the venue goes back to. A venue that says "No backup
   with mez Cloud" cannot be chosen. Give this computer's till a name (the
   old computer keeps its own name in the list of devices) and press
   **Bring it back**.
6. **Wait, and leave the page open.** mez brings the backup down, checks
   it, and starts itself again on your venue. A small venue takes seconds;
   years of sales on a slow line take minutes. Do not reload the page and
   do not close it.
7. The page says **"<your venue> is back"**, and that it is paired to your
   mez Cloud account again, with the address the back office opens at from
   away. Press **Sign in** and use your own PIN, the one you had. Look at
   the last invoices before you sell: they should be the last ones you
   remember, less at most the [last half
   minute](#what-to-know-before-you-rely-on-it). The next invoice carries
   on from the last.
8. **Go to the tills and tablets**, and read on.

#### What the tablets do

A till or a tablet is a browser that remembers two things: the address it
opens mez at, and its pairing. Nothing goes looking for the new computer.
So it depends on the address.

- **The new computer has the old one's address** (the same numbers, like
  `192.168.1.20`, and the same port). Nothing is paired again. A tablet
  that was off opens on Staff Login, and staff sign in with their PINs as
  before. A tablet that was left on said **"This computer has no venue
  yet"** while the new computer had none, kept its pairing, and carries
  on by itself within a few seconds of the venue being back: on the
  screen it was on if its sign-in is still good, on Staff Login
  otherwise. To give the new computer the old address, set it in the
  router (a reserved address) or in the computer's network settings. The
  old address is the one in each tablet's address bar.
- **The new computer has another address.** Each tablet is paired again:
  in the back office, **Devices**, **Pair a device**, and on the tablet
  open the new address and enter the code. A pairing made at the old
  address is not carried to a new one, even on the same tablet.
- **A tablet that shows "Pair this terminal"** at the old address was
  paired after the last backup, or was unpaired before it. The venue that
  came back does not know it. Pair it again as above.

The old computer's own till is still in the list under **Devices**, and
nobody holds it now. Revoke it.

#### What comes back, and what you do again

Back, as of the last backup: the menu and its photos, the staff and their
PINs, every order, payment and invoice, the open shift, the floor plan,
the settings, the printers and which station prints where, and the list of
paired devices.

**The backup is on again by itself**, to mez Cloud, from the moment the
venue is paired. There is nothing to turn on. (A venue restored by hand
with `mez restore` does not back up until you set it; this one does.)

To do again:

- **Printers on the network** work if the new computer is on the same
  network as they are. Print a test page from **Printers**. A printer that
  was installed in Windows on the old computer will need installing on the
  new one.
- **Anything you had written in `config.toml`** or in the service's
  environment: a port other than 7777, a shorter backup interval, and
  your payment gateway's keys if guests paid online
  ([`running.md`](running.md)). None of it was ever in the backup.

The browser on the new computer was paired as a till in step 5, under the
name you gave it. The back office opens in it with the same pairing.

#### If the page did not get to "is back"

Bringing a venue back does not depend on the page that asked. Once mez
Cloud has handed the backup over, mez finishes by itself, and a page that
was closed, reloaded or lost its way only misses being told.

- **"Open mez again"**, or a page you reloaded or closed during step 6.
  The page can no longer be told how it went, and your venue may well be
  there. Open `http://localhost:7777` on the new computer. If it asks for
  a pairing code or shows Staff Login, the venue is back: go on. If it
  shows the setup wizard, nothing was changed: start again at step 2.
- **"Can't reach mez"**. mez did not answer after it started again. Check
  it is running (on Windows, `mez service status` in an administrator
  terminal, and `mez service start`), then open it as above. The venue is
  put in place when mez starts.
- **"This till could not be paired to it from here"**, or the venue is
  back and this browser shows **Pair this terminal**. On the new computer,
  run `mez pair` in a terminal and type the code it prints into the page.
- **"It could not be paired to your mez Cloud account again"**. The venue
  is back and sells. It is not reachable from away and it is **not backing
  up**. In the back office, **Devices**, **Connect to mez Cloud**, with a
  code from your mez Cloud account. Do it the same day.
- **"It is still being paired"** and nothing more. Look at **Devices** in
  a minute; if the card still offers **Connect to mez Cloud**, do as the
  line above says.
- **Nothing arrives on the phone.** The number must be the one the account
  is under, typed with its country code. mez Cloud answers the same way
  whether or not the number has an account, so a wrong number looks like a
  slow message.

This procedure was carried out on 2026-10-13 on Windows, against a
stand-in for mez Cloud on the same machine: a venue with a printer, a
paired tablet and one sale was killed without warning; a new install at
the old address was brought back by phone number and code; the tablet,
off in between, opened on Staff Login with the pairing it held and rang
invoice two; the printer and the open shift were there; a second browser
at another address was paired with a code from `mez pair`. And again the
same day with the tablet left on and signed in: it waited on "This
computer has no venue yet", through a reload too, and was back on its
order screen, signed in, seconds after the venue was, and rang a sale. It
has not been done against mez Cloud itself, nor with tablets on a real
network.

### Reading a backup without restoring it

`mez mirror` opens the back office over a copy of a backup, to read: the
reports, the menu, the stock and the staff as they were when the backup was
last written. The venue's computer does not need to be on, and nothing is
restored onto anything. It runs on any computer that can reach the backup.

```
mez mirror -from D:\mez-backup
```

or a bucket, or a saved `backup.json`, exactly as `mez restore` takes them.
It says what it has opened and how to get in:

```
A mirror of Corner Cafe, as it was at 11 Oct 2026 23:10.

  Open          http://127.0.0.1:8090/backoffice/
  Pairing code  7K3M-9QX2   (for a browser not paired to this mirror before; good
                until 23:42, once. Start the mirror again for another)
  Remembered    0 browsers paired before, in C:\Users\you\AppData\Roaming\mez\mirror
```

Open the address in a browser on that computer, enter the code, and sign in
with the PIN of someone who manages the venue: the PINs are the venue's own,
as the backup holds them. The bar says "Mirror, as of 23:10": when the
venue last wrote something this copy holds, in the venue's time. Beside it
is "Away from the venue" while the venue is still sending its backup, and
"Nothing new from the venue" once the copy is more than two minutes
behind: a venue that is switched off, has no internet, or has had a quiet
few minutes. The copy cannot tell which. A
browser is paired once: the next time the mirror is started it is
remembered, and only the PIN is asked.

What to know:

- **Nothing can be changed.** Anything that would change the venue is
  refused, in a sentence, whatever the screen offers. Nothing is printed,
  and no guest can order from it.
- **It follows the backup while you are using it.** Once a minute it
  looks for anything the venue has backed up since, and shows it; whoever
  is signed in stays signed in. Every screen it draws is as of a moment,
  and that moment moves. Left open and untouched it asks the backup
  nothing, so the first screen after a quiet spell is the old copy, and
  the next is up to date. `-follow 5m` looks less often, `-follow 0`
  never: the mirror then stays as it was when started.
- **It listens on its own computer only**, at `127.0.0.1:8090`, unless
  `-listen-addr` says otherwise.
- **Three wrong PINs in a row lock that person on the mirror for a day.**
  Not at the venue: the venue never hears of it. While locked, the right
  PIN reads as a wrong one, and starting the mirror again does not lift
  it. Nothing on a screen lifts it either, since a mirror changes nothing:
  it lifts by itself after a day.
- **What a mirror remembers is one small file for each venue**, in
  `mez/mirror` under your configuration directory (the mirror says where
  when it starts; `-state-dir` puts it elsewhere): the browsers paired to
  it and the locks. No PIN and no token is in it. Deleting the file unpairs
  every browser and lifts every lock.
- **The venue's own tills and back offices do not open a mirror.** Only a
  browser paired with the mirror's own code does, so a device revoked at
  the venue has no way in through an old backup.
- **mez Cloud can let the account's owner in, if the mirror is told its
  key.** `-cloud-key` takes the `public_key` out of the venue's
  `cloud.json`, which is beside the venue's database and not in its
  backup. The owner, signed in to mez Cloud, is then let in with no PIN
  and no pairing code, to read, for twelve hours. It works only for a
  venue that was paired to mez Cloud when the backup was written, and
  whose owner and "mez Cloud" device had not been turned off at the venue
  by then. Without the flag, nothing mez Cloud presents opens a mirror.
  A public key is no secret. Beside the mirror's state file is a folder
  ending `.spent`, holding for an hour or so the mark of each sign-in the
  cloud has made, so that none is used twice.
- **The copy is kept in the system's temporary folder and removed when the
  mirror stops** (Ctrl-C). A mirror that is killed leaves it behind, and
  the next one started says where: it is a copy of the venue's sales, so
  remove it.
- **The backup is only read.** A mirror writes nothing to the folder or
  the bucket, and the venue never hears of the browser paired to it.
- `-generation NAME` opens an older run than the newest, by its name from
  `mez restore -list`.

This procedure was carried out on 2026-10-07 on Windows: a venue made three
sales, its server was killed without warning, and it was restored from its
backup folder into an empty directory. All three invoices and the photo
were there, mez started on it, the paired till signed in, and the next sale
was invoice four.

### Copying it by hand

You can still copy the data directory yourself, for a snapshot before an
upgrade. The database is SQLite in WAL mode, so copy it while mez is
**stopped**, or the copy may miss the latest sales.

```sh
# Linux
sudo systemctl stop mez
sudo tar czf mez-backup-$(date +%F).tgz -C /var/lib/mez .
sudo systemctl start mez

# Docker, in the compose file's folder
docker compose stop
docker run --rm -v mez-data:/data -v "$PWD":/backup alpine \
       tar czf /backup/mez-backup.tgz -C /data .
docker compose start
```

On Windows, stop the service, copy `C:\ProgramData\mez`, and start it
again. On a Mac:

```sh
sudo /Applications/mez.app/Contents/MacOS/mez service stop
sudo tar czf ~/mez-backup-$(date +%F).tgz -C "/Library/Application Support/mez" .
sudo /Applications/mez.app/Contents/MacOS/mez service start
```

## Is a newer mez out?

**Which mez this is:** the back office's **Settings** says it under its
sections ("mez v0.2.0-beta.4"), the till at the foot of its categories,
and `mez version` in a terminal on the computer. Health no longer says it
to anyone who asks (ADR-703): which build a venue runs says which faults
it has.

**With mez Cloud**, the back office says when a newer release is out:
on the dashboard, under **Needs attention**, "mez v0.2.0-beta.5 is out"
(for whoever may change the settings), and in **Settings**, under the
version, with **What changed**, its page. mez Cloud names the newest
release to the venue on the connection the venue already holds, and the
venue works out whether it is newer than the one it runs; it hears within
the hour of mez Cloud knowing. Nothing is downloaded or installed by
itself: the upgrade is yours, below. (mez Cloud does not name releases
yet; until it does, look as below.)

**Without mez Cloud, nothing tells you.** mez never asks the internet
anything by itself, so it does not know; a relay of your own names no
release either. Look under **Releases** at
https://github.com/mez-pos/mez/releases. To be told, sign in to GitHub,
open that repository and choose **Watch**, **Custom**, **Releases**:
GitHub emails you when one is published.

A release's page says what changed and whether anything must be done
before upgrading. A pre-release (a beta) is marked as one there.

## Upgrading

1. Check the backup: **Settings**, **Backup** says Backing up; press
   **Back up now**. mez also copies the venue's database beside itself
   before it upgrades it (ADR-553): `mez.db.before-upgrade-schema71-20261117T091312Z`
   in the data directory is the database as it stood at schema version
   71, taken at that time (UTC), and the newest three are kept. The copy
   is taken by the mez being installed, so it is there from the first
   upgrade to a release that has it. If it cannot be taken (a full disk),
   nothing is upgraded and mez says so. Migrations only go forward, and
   an older mez refuses a database a newer one has migrated, naming the
   release to run instead and the copy to go back to (ADR-552;
   v0.2.0-beta.4 and older do not check, and must never be run on it).
2. Put the new mez in place. Migrations apply by themselves when it starts.
   - **Windows, installed:** run the newer installer over the old one. It
     stops the service, replaces `mez.exe` and starts it again.
   - **Windows, by hand:** `mez service stop`, replace `mez.exe`,
     `mez service start`.
   - **macOS:** open the newer package (Open Anyway again, as the first
     time). It stops mez, replaces mez.app and starts it again, then opens
     the till.
   - **Linux:** `sudo systemctl stop mez`, `sudo install -m 755
     mez_<version>_linux_amd64 /usr/local/bin/mez`, `sudo systemctl start
     mez`. Install the release's `mez.service` over the old one too, then
     `sudo systemctl daemon-reload`: set `MEZ_TIMEZONE` in it again, and
     anything in `/etc/mez/mez.env` or a drop-in is kept.
   - **Docker:** the newer release's `docker-compose.yml` in place of the
     old one, in the same folder, with your edits made again, then
     `docker compose up -d` ([Docker](#docker)). From a clone, `git pull`
     and `up -d --build` with the second file.
3. Check `mez version` says the new version and `/api/v1/health`
   reports `"db": "ok"`.
4. Load every screen that was open again: the till, the waiters'
   tablets, the kitchen's displays and the back office (a browser's
   reload; in the mez app on a tablet, close it and open it again). A
   screen open across the upgrade runs the release it was loaded with
   until then, and draws what the new one added as the old one did: a
   dish marked egg (ADR-623) as a plain veg dot, for one.

Paired devices stay paired across an upgrade.

### Going back

If an upgrade goes badly (it stops partway, or the new release does not
do what the old one did), the copy taken before it is the way back.
Everything done after the upgrade (sales, staff added, devices paired,
settings changed) is only in the upgraded database: going back sets it
aside, and the venue trades on from the copy.

1. Stop mez, and leave it stopped until the last step. On Windows, in an
   administrator terminal: `mez service stop`. With systemd: `sudo
   systemctl stop mez`. On a Mac, in Terminal: `sudo
   /Applications/mez.app/Contents/MacOS/mez service stop`.
2. Put the copy back (ADR-554). On Windows, in the same terminal:

   ```sh
   mez go-back
   ```

   On Linux: `sudo -u mez /usr/local/bin/mez go-back -data-dir
   /var/lib/mez`. On a Mac: `sudo -u _mez
   /Applications/mez.app/Contents/MacOS/mez go-back`. It puts back the copy from before the last upgrade, or,
   after an upgrade that stopped partway, the one that upgrade began
   from; it checks the copy is sound and holds the same venue, and sets
   the upgraded database aside as `mez.db.upgraded-<time>`, with its log
   and everything else that was its own. Nothing is removed, the copy
   included. `mez go-back -list` shows the copies and which it takes;
   `mez go-back -copy NAME` puts back another. Where invoices or credit
   notes were issued after the copy was taken, it says which: the copy
   does not know their numbers and will issue them again, and a tax
   document's number is not used twice, so ask your accountant how to go
   on before selling (ADR-342).
3. Install the release you had over the newer one, and start it. Check
   `mez version` says that version and `/api/v1/health` reports
   `"db": "ok"`, then look at
   the last invoices before selling. The backup begins a run of its own
   beside the earlier ones, as after a restore.

**By hand**, with a release that has no `mez go-back`: with mez stopped,
in the data directory (`C:\ProgramData\mez` on Windows, `/var/lib/mez`
on Linux; every release with a Mac package has `mez go-back`), rename `mez.db` to, say, `mez.db.upgraded-20261117`, and
`mez.db-wal`, if it is there, to `mez.db.upgraded-20261117-wal`: the log
holds what the database has not yet taken in, and the two are a pair
only under matching names. Delete `mez.db-shm`, `mez.db.upgrading`, the
folder `.mez.db-litestream` and the file `.mez.db-litestream-for`, where
they are there: left, the backup would carry the upgraded database's
history on into the copy. Copy (do not rename) the copy from before the
upgrade to `mez.db` (on Linux, `sudo chown mez:mez
/var/lib/mez/mez.db`), then go on from step 3.
