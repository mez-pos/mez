# Hardware: printers, cash drawers and tablets

What mez needs from a receipt printer, a cash drawer and a tablet, how it
reaches them, and what it cannot use. Read it before buying anything.

**No printer has been printed on yet.** Everything here is taken from the
bytes mez sends, which its tests check against the published command set,
and not from a printer on a counter. No make or model is listed as working
because none has been tried. The test print below takes a minute and tells
you about yours; if you run it, the result is worth an issue on the
repository, pass or fail.

- [What a printer needs](#what-a-printer-needs)
- [Two ways to connect one](#two-ways-to-connect-one)
- [Paper](#paper)
- [Try it before service](#try-it-before-service)
- [What is printed, and where](#what-is-printed-and-where)
- [What the text can hold](#what-the-text-can-hold)
- [The cash drawer](#the-cash-drawer)
- [When a print does not come out](#when-a-print-does-not-come-out)
- [Finding a printer on the network](#finding-a-printer-on-the-network)
- [Tablets](#tablets): [the mez app](#installing-the-mez-app),
  [updates](#updates), [keeping it in mez](#keeping-it-in-mez), [the way
  out](#the-way-out), [an iPad](#an-ipad), [a tablet that cannot take the
  app](#a-tablet-that-cannot-take-the-app)
- [The computer mez runs on](#the-computer-mez-runs-on)
- [Not supported](#not-supported)

## What a printer needs

A thermal receipt printer that speaks **ESC/POS**, the Epson TM command
set. Most 80mm and 58mm receipt printers sold to cafes do, under many
names; the box or the manual says "ESC/POS" or "Epson compatible".

mez uses a small part of it, and a printer has to do all of this part:

| What | Command | Used for |
|---|---|---|
| Reset, and code page PC437 | `ESC @`, `ESC t 0` | The start of every print |
| Left, centre, right | `ESC a` | Headings, totals |
| Bold, underline | `ESC E`, `ESC -` | Totals, the test page |
| Wider and taller text | `GS !` | The venue's name, the total, the table on a kitchen ticket |
| Feed | `ESC d` | Space between parts |
| Barcode, Code 128 | `GS k 73` | The invoice or credit note number at the foot of a receipt |
| QR code, model 2 | `GS ( k` | The test page only |
| Cut | `GS V` | The end of every print |
| Drawer pulse | `DLE DC4` | The cash drawer, see [below](#the-cash-drawer) |

A printer with no cutter should pass over the cut and leave you to tear the
paper. A printer that cannot draw a Code 128 barcode prints the receipt
without one, or prints stray characters in its place: the test page shows
which.

## Two ways to connect one

**On the network**, by its IP address. This is the way to prefer, and the
only way on Linux, in Docker and on macOS. The printer has an Ethernet or
Wi-Fi port and listens on TCP port 9100, as network receipt printers do.
mez opens a connection, writes the print, and closes it.

- The address is an IP on the venue's own network, such as `192.168.1.50`,
  with `:port` after it if the port is not 9100. A name (`printer.local`)
  is refused, and so is any address out on the internet (ADR-259).
- Give the printer a **fixed address**: a DHCP reservation in the router,
  or a static address set on the printer. A printer whose address changes
  overnight is a printer mez cannot find in the morning.
- The printer's own self-test slip usually shows its address: hold the feed
  button while switching it on.
- Prefer a cable to Wi-Fi where one can be run. A print is retried when the
  network drops it, but a kitchen ticket that arrives a minute late is
  still late.

**By USB, on Windows only**, through a printer installed on the same
computer mez runs on. In the back office choose **USB, on this computer
(Windows)** and give the printer's name exactly as Windows shows it under
Printers. mez hands the print to Windows as raw bytes, untouched, so:

- The printer must be installed in Windows first, with the maker's driver
  or with Windows's own "Generic / Text Only" driver. Either passes raw
  bytes through.
- It must be plugged into **this** computer. A printer shared from another
  computer (`\\PC\Printer`) is refused.
- The Windows service runs as its own account
  ([`deploy.md`](deploy.md#windows)); a printer installed on the computer
  is installed for every account.

On Linux and in Docker a USB printer cannot be used: a printer set to USB
there fails at once, with the reason on the print queue.

Bluetooth and serial printers are not supported directly. One that Windows
has installed as a printer may work through the USB route above, since
Windows hides the cable; this has not been tried.

## Paper

| Roll | Characters across | Setting |
|---|---|---|
| 80mm | 48 | The default |
| 58mm | 32 | Choose **58mm** for the printer in the back office, `-paper 58` for the test print |

These are the widths in the printer's standard font. Some 80mm printers
print 42 characters across in it, not 48; laid out at 48, their lines wrap.
The ruler on the test page shows this at once: in the back office, under
Printers, choose "80mm, 42 characters" for such a printer, and every
receipt, kitchen ticket and Z-report it prints is laid out at 42.

## Try it before service

From the computer mez will run on, with nothing set up and the server not
running:

```sh
mez --test-print 192.168.1.50              # 80mm, 48 characters
mez --test-print 192.168.1.50 -columns 42  # 80mm, 42 characters
mez --test-print 192.168.1.50 -paper 58    # 58mm
mez --test-print 192.168.1.50 -drawer      # and open the drawer
```

One slip should come out and be cut, with:

- a line of digits that fills exactly one line, no more and no less (on
  80mm, if it runs onto a second line, try `-columns 42`);
- a line of smaller digits (Font B, which a receipt uses for a dish's
  choices) that also fills one line;
- left, centre and right text, bold, underline, and text at double height,
  double width and both;
- a barcode that a phone reads as `INV/26-27/000001`, a first invoice's
  number as a receipt prints it at its foot;
- a QR code that a phone reads as `mez printer test OK`;
- with `-drawer`, the drawer open.

If all of that is right, everything mez prints will be. If one part is
wrong, that part is what your printer does not do.

For a USB printer, write the page to a file and send it through Windows:

```
mez --test-print x -save test.bin
copy /b test.bin \\THIS-PC\ShareName
```

in Command Prompt, not PowerShell (the address is not used with `-save`,
and the printer has to be shared under a name for `copy` to reach it). Or
add the printer in the back office under **Printers** and choose **Test
page**, which goes through the same path a receipt does. That test page
never opens the drawer.

## What is printed, and where

| Print | Goes to | Cut | Drawer |
|---|---|---|---|
| Receipt, with the invoice | The receipt printer | Partial, so it hangs | Opens, if cash was taken |
| A reprinted receipt | The receipt printer | Partial | Stays shut |
| Credit note, for a refund or a void | The receipt printer | Partial | Opens, if cash went back |
| Kitchen ticket | The printer of the station each item is made at | Full | |
| Z-report | The receipt printer | Full | |
| Test page | The printer tested | Partial | Only with `-drawer` |

A venue has one receipt printer, and each station (kitchen, bar) may have a
printer of its own or none. They are set in the back office under
**Printers**, **Where things print**. One printer can do everything: make
it the receipt printer and give it every station.

A station with no printer gets no paper ticket: its orders are on the
kitchen display, which needs no printer at all. Nothing is queued for it,
and nothing counts as not printed. A station with no printer **and** no
kitchen display in front of it sees nothing of its orders: give it one or
the other. A receipt is different: at a venue with no receipt printer it
is kept, unprinted, and the Print queue counts it, to print when a
printer is set up.

## What the text can hold

mez sends plain ASCII and nothing else, because it is the one thing every
ESC/POS printer prints the same. So, on paper:

- `₹` prints as `Rs.`, `£` as `GBP`, `€` as `EUR`.
- Accented Latin letters lose their accents: `Café` prints as `Cafe`.
- **Anything else prints as `?`**: Devanagari, Tamil, Arabic, Chinese,
  emoji. An item named in Hindi is a row of question marks on the kitchen
  ticket.

The screens show every script; only the paper is limited. If your menu is
not in Latin letters, give each item a Latin name for now.

## The cash drawer

The drawer plugs into the **printer**, not the computer: the socket on the
back of the printer marked DK or with a drawer symbol, which takes the
phone-style plug on the drawer's cable. mez tells the printer to pulse it.

- It must be on the **receipt printer**. Nothing else is ever told to open
  a drawer.
- It opens when a receipt prints for a sale that took cash, and when a
  credit note prints for cash handed back. It opens as the print starts,
  not after.
- It does not open for a card or UPI sale, for a reprint, or for a
  Z-report.
- **Nothing on the till opens the drawer by itself.** Paying cash in or
  out of the drawer, and counting it at the end of a shift, do not open
  it: use the drawer's key, or leave it on the latch while counting.
- If the receipt printer is off or out of reach, the drawer does not open
  either. Keep the key where the cashier can find it.

What mez sends is fixed: the real-time pulse command (`DLE DC4 1`), on
**pin 2** of the socket, for **200 milliseconds**. There is no setting for
the pin or the length.

- Nearly all single drawers are wired to pin 2. A second drawer on pin 5
  cannot be opened.
- Some printers act only on the older pulse command (`ESC p`), or have the
  real-time one switched off in their settings. On those the drawer will
  not open from mez. `mez --test-print ADDRESS -drawer` settles it in ten
  seconds, and it is the thing to check before buying a printer for a
  till.
- The drawer has to suit the printer: most printers drive a 24 volt
  drawer, some 12. The printer's manual says which.

A drawer with its own USB or network connection is not supported.

## When a print does not come out

Every print is kept in the database before it is sent, as the exact bytes,
so nothing is lost when a printer is off, jammed or out of paper.

- A print that fails is tried again by itself: after 2 seconds, then 4, 8
  and so on up to every 5 minutes, ten times in all, over about a quarter
  of an hour. Long enough to change a roll.
- After the tenth it stops and waits for a person. The till's **Print
  queue** lists it, and it can be sent again from there once the printer
  is back.
- Each printer has its own line: a jammed bar printer holds back the bar's
  tickets and nobody else's.
- The screens say only **Could not reach the printer**. What the network
  said is in the server's log (`mez.log`, or the Windows event log).
  [`troubleshooting.md`](troubleshooting.md#the-printer-is-not-found-or-will-not-print)
  has what to check.
- A print the printer accepted counts as printed. A network printer does
  not say whether paper came out, so mez cannot tell an empty roll or an
  open lid from a good print. Somebody looking at the printer can.

## Finding a printer on the network

The setup wizard can search for a printer. (The back office's **Printers**
screen cannot: there a printer is added by its address or its Windows
name.) The search tries port 9100 on every address of the networks the computer is
on (up to four, 254 addresses each, skipping virtual adapters), and on
Windows lists the printers installed on the computer.

It finds **candidates**. Anything that answers on port 9100 is listed,
which includes office printers that are not receipt printers, and a
printer on another network or a different port is not found. Pick one and
print the test page: that is the proof.

On Linux and in Docker only the network is searched. In Docker the search
looks at the container's network, not the venue's, and finds nothing:
enter the address by hand.

## Tablets

A till or a kitchen display is any tablet or phone with a browser, open
at the mez PC's address, as it always has been. Three ways to make one
stay put:

- **An Android tablet: the mez app.** Android 10 or later. Full screen,
  awake through service, the kitchen chime without a tap, and it finds the
  PC again if the router gives the PC a new address. Made a kiosk, it is
  also back in mez after a restart, and no other app can be opened.
  Installed from the PC itself, with no Play Store and no internet.
- **An iPad: the browser, on the home screen.** Safari opens mez full
  screen from an icon; Guided Access keeps it there.
- **A tablet that cannot take the app yet**: a kiosk browser.

**No real tablet has run the app yet.** What follows was walked on an
Android 13 tablet emulator, and not every path even there (a pinned
tablet's restart, Android 17 beyond its permission); the iPad's way has
not been tried on an iPad. If you run either, the result is worth an
issue on the repository, pass or fail, with the tablet's make, model and
Android or iPadOS version.

### Installing the mez app

The app comes from your mez PC, when its release carries one: the
release notes say whether it does. On the back office, **Devices**,
**Pair a device**, a till or a kitchen display: it shows one QR code and
the pairing code. A mez that carries no app says so there; use a browser,
or a kiosk browser, below.

1. Scan the code with the tablet's camera app. It opens mez in the
   tablet's browser, which offers **Get the mez app for this tablet**:
   **Download the mez app**. The pairing code is not used by this.
   Without a camera, type the address shown beside the code into Chrome:
   the page has the same download under its form.
2. Chrome warns that the file might be harmful: download it anyway. It
   comes from your own PC.
3. Open it from the notification or **Downloads**. Android says the
   tablet is not allowed to install apps from this source: **Settings**,
   **Allow from this source**, then back, and **Install**.
4. **Open**. The app starts on **Pair this tablet**: **Scan the code**
   reads the same code on the PC again (allow the camera when Android
   asks), or type the address the PC shows. On Android 17 and later mez
   then says it needs the venue's wifi: **Continue**, and allow **Nearby
   devices** when Android asks, or the app cannot reach the PC.

**Use this browser instead**, on that first page, pairs the tablet's
browser with the code and no app.

If the tablet cannot fetch the app from the PC, the release your PC runs
lists the same app as a file, `mez_<version>_android.apk`: download it on
any computer, copy it to the tablet, and open it there.

The app keeps the PC's address, and the pairing, as a browser would. If
the router gives the PC a new address, the app asks for `mez.local` on
the venue's wifi, checks that the PC answering is the one that holds this
tablet's pairing, and goes back to the till there by itself.

### Updates

The app on a tablet comes from the PC, so updating mez on the PC updates
the tablets. The app asks the PC now and then, fetches the newer app, and
checks it is mez's, signed by the same key, before it says anything.

On an ordinary tablet it waits for a quiet moment: nobody has touched the
screen for two minutes, no order is open on the till's screen and nothing
is on its way to the PC, no payment or drawer count is under way, and a
kitchen display's board is clear. Then it shows **An update for mez**.
**Update now**; Android asks you to confirm. The first time it also asks
whether mez may install apps:
**Settings**, **Allow from this source**, back, and tap **Update now**
once more. On a tablet with Google Play, Play Protect may offer to scan
mez: under **More details**, **Install without scanning**. When it is
done Android leaves the tablet on its home screen: open mez again.
Whoever was signed in signs in again; orders are kept on the PC. **Not
now** asks again four hours later, or when mez next starts, and an offer
nobody answers goes back to the till after two minutes.

A kiosk (below) asks nobody: once the till has been quiet for ten
minutes it installs the update itself, between services, and comes back
locked.

### Keeping it in mez

**An ordinary tablet** keeps Android's navigation controls available.
Back returns to the previous page or puts mez in the background at the
first page. Home and Recents work normally. You can still pin mez yourself
using Android's screen pinning controls.

**An ordinary tablet, kept on mez.** For a till that should stay a till
without making it a kiosk: open the way out (below) and choose **Keep
this tablet on mez**. Android pins mez to the screen each time mez
starts and shows **App is pinned**: **Got it**. Home and the app switcher
then stay in mez. Android's own unpin gesture still works for anyone who
knows it, until mez next starts; **Stop keeping it on mez**, in the same
place, turns it off. Not yet tried on a real tablet.

**A kiosk: the app as the tablet's device owner.** Home, the app
switcher and the notifications do nothing, a restart comes back to mez,
and updates install by themselves. It is set once, with a computer:

1. The tablet must have **no accounts**: a new tablet, or one reset to
   factory settings, set up without signing in to Google.
2. Install the mez app and pair it, as above. Once the till shows,
   open Android's Settings.
3. **Settings**, **About tablet**: tap **Build number** seven times. Then
   **Settings**, **System**, **Developer options**: turn on **USB
   debugging**.
4. On a computer with Android's platform tools (`adb`), the tablet
   plugged in by USB and the computer allowed when the tablet asks:

   ```sh
   adb shell dpm set-device-owner com.mezpos.meztablet/.Admin
   ```

   Its answer starts with "Success". Turn **USB debugging** off again,
   and open mez: it locks the tablet.

A kiosk keeps the power menu, so it can be switched off and restarted.
If the PC does not answer, **Can't reach the mez PC** offers **Wi-Fi
settings**, which opens Android's Wi-Fi panel without leaving the lock.
Factory reset, safe mode and new users are turned off while it is a
kiosk.

### The way out

Hold **two fingers still anywhere for three seconds**. **Let this tablet
out** lists who may: anyone whose role may pair and remove devices (the
owner, and any role given that). Choose them and type their PIN; the PC
checks it, as the till checks a manager's approval, and a wrong PIN counts
towards the same lockout. Open, it offers **Android's settings**, **Pair
this tablet again**, and on a locked tablet **Leave mez**. Android's
settings and Leave mez lift the lock while you are away: a kiosk locks
again when mez is back in front (Home brings the till back), and a
tablet you pinned yourself stays unpinned until you pin it again, and one
kept on mez is pinned again when mez is back in front. A kiosk also
offers **Release it**: unlocked, mez no longer its device owner, and not
pinned either; making it a kiosk again takes the computer once more. A
way out nobody uses goes back to mez by itself after a minute.

The PIN is checked by the PC: with the PC down the PIN cannot be checked,
so the way out does not open, and the page says so. A way out with no PIN
behind it would be one for anyone. What a tablet whose PC is down still
offers: Android's own unpin gesture on a tablet you pinned; on **Can't reach
the mez PC**, pairing again (no PIN, since the PC may have moved) and, on
a kiosk, **Wi-Fi settings**.

### An iPad

An iPad cannot take the app; Safari can make mez a home-screen app.

1. In Safari, open the PC's address (`http://<the PC's address>:7777`)
   for a till, or `/kitchen` on the end for a kitchen display.
2. **Share**, **Add to Home Screen**. The icon is mez's, named **mez
   Till** or **mez Kitchen**, and opens full screen.
3. Open mez from the icon and pair it there: type the code. iOS keeps a
   home-screen app's storage apart from Safari's, so a pairing made in
   Safari, or by scanning the code with the camera, stays in Safari.
4. To keep it there: **Settings**, **Accessibility**, **Guided Access**:
   on, with a passcode. In mez, triple-click the top button (or the Home
   button) and **Start**. Then **Settings**, **Display & Brightness**,
   **Auto-Lock**: **Never**, so the screen stays on through service.

### A tablet that cannot take the app

An Android tablet older than Android 10, one its owner may not install
apps on, or a mez that carries no app: a kiosk browser, such as FreeKiosk
(free and open source) or Fully Kiosk Browser, does much of what the app
does, but does not find the PC again after an address change. Set its
start page to the PC's address, `http://<the PC's address>:7777`, or
`/kitchen` on the end, and pair it in the page with a code. Neither has
been tried with mez yet.

Use the address, **not `mez.local`**: Chrome's **Always use secure
connections** leaves private addresses such as `192.168.1.20` on plain
HTTP but not names, and older Android tablets cannot look up `.local`
names at all. Reserve the PC's address in the router, as for every tablet
in a browser.

## A keyboard or a bump bar on the kitchen display

A kitchen display can be worked without touching the screen: plug a USB
keyboard, or a bump bar (a keyboard with a few large keys), into the
computer or tablet that shows the board. Nothing needs setting up in mez.

| Key | What it does |
|---|---|
| 1 to 9, and 0 | Picks the ticket with that number; 0 picks the tenth. The numbers show on the tickets once a key has been pressed, and stay on that display. A ticket past the tenth is reached with the arrows. |
| Enter or Space | Does what the picked ticket's button says: Start, or Ready. With no ticket picked, the first ticket on the screen (the oldest, on the first page). |
| The arrows | Step to the next ticket, or the one before. |
| Backspace | For five seconds after Ready, undoes it. After that, brings back the last ticket sent to the pass. |
| Escape | Lets go of the picked ticket. |

Each move can be undone for five seconds from the message at the top of
the board. A dish is marked done with a tap, not a key. A ticket picked
and then readied on another display is let go: Enter then does nothing
until another ticket is picked, or Escape is pressed. The expo's board
(a station set up as the expo) takes the same keys for its orders: 1 to
9, and 0, pick one, Enter serves what of it is on the pass (with none picked,
the first order with food on the pass), and Backspace undoes the last
Served for five seconds, unless the screen is touched. If the bump bar's
keys can be set, set its Bump key to Enter and its Recall key to
Backspace. The same list is on the screen that asks "Which station is
this?", and under **Display** at the foot of the board.

## The computer mez runs on

Any Windows, Linux or Mac computer that can stay on through service. Two
things about it matter more than its speed:

- **An SSD, not a spinning hard disk.** mez puts every change to a sale on
  the disk before it tells the till it is in, so an invoice that was printed
  and handed over is still there after a power cut, and its number is never
  given to the next sale (ADR-562). Measured on one PC with both: a sale's
  write takes about 1 ms on its SSD and about 55 ms on its hard disk, and
  in a rush, with several tills at once, the hard disk's waits add up to
  half a second or more. A till on a hard disk works; one on an SSD does
  not make anyone wait.
- **A UPS** (a battery the computer plugs into) if the power at the venue
  goes off. mez keeps through a power cut everything the till was told is
  in, a bill half rung up included, but the tills and the printers stop,
  and the computer has to start again before anything more can be sold.
  Ten minutes of battery is enough to finish the bill in hand and shut
  down.

Keep a backup on another disk or a USB stick as well (the wizard asks for
one): a power cut is not the only way a computer's disk is lost.

## Not supported

- Printers that do not speak ESC/POS: Star printers in their own Star
  mode (many can be switched to ESC/POS emulation), label printers, and
  office inkjet or laser printers.
- Dot-matrix (impact) kitchen printers. The layouts assume a thermal
  printer's widths, and none has been tried.
- USB printers on Linux, in Docker and on macOS.
- Printers shared from another computer.
- Printing from the tablet or phone itself. Every print goes from the
  server, which is why a tablet needs no printer set up on it.
- The mez app on Android older than 10, or from an app store. A browser
  still works on any tablet.
- Scripts other than Latin on paper, logos and images.
- A second cash drawer, a drawer on pin 5, and a drawer not wired through
  the receipt printer.
- Knowing the printer's state: paper out, lid open, cutter jammed.
- Card machines, barcode scanners, scales and customer displays. A USB
  barcode scanner types like a keyboard and needs nothing from mez, but
  no screen is built around one.
