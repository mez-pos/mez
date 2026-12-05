# Phase 21 - mez on a Mac, and a venue made in a container

## Goal
A Mac at the venue is a place mez is installed, as a Windows PC is: one
package from the release, double-clicked; mez starts with the Mac before
anyone signs in and is started again if it dies; an icon opens the till.
Nobody opens Terminal or Docker. And a venue run in Docker is made in the
browser by the same wizard, its tablets told an address they can reach.

Opened 2026-12-05 at the owner's word, from an install on a MacBook
through Docker: mez ran, and the venue could not be set up or the back
office reached from the Mac's browser; and "can we not make a native app
for macOS, just like Windows".

## What was found (2026-12-05, by reading; no Mac and no Docker engine on the developer's PC)
- **A release has a bare `mez_<version>_darwin_arm64` and nothing around
  it**: no package, no service (`mez service` answers "this is for
  Windows"), no icon. Its data goes to `./data`, beside wherever it was
  started. Downloaded by a browser it is quarantined, and macOS refuses to
  run it until it is allowed by hand. There is no build for an Intel Mac.
- **In a container the wizard never opens.** It answers a browser at
  loopback only (ADR-266), and a published port arrives from Docker's
  gateway, never from loopback. The Mac's own browser, at `localhost:7777`,
  is told "Setting up is done on the computer mez is installed on. Open
  mez there, from its shortcut or at localhost in a browser" (`NotSetUp`,
  `web/shared/screens/PairScreen.tsx`): the very thing it is doing, and
  Check again is the only button. `deploy.md` says to run `mez setup` in a
  terminal first; the page does not.
- **The `docker-compose.yml` beside a release builds from source**
  (`build: context: ..`), so downloaded alone it fails until edited by
  hand, and the image's package on ghcr.io is still private (the owner's
  to make public, `STATE.md`).
- **A container tells tablets its own address.** Pair a device draws the
  server's addresses and their QR codes (ADR-367) from the machine's
  adapters, which in a container are Docker's (172.17.0.2), and `mez.local`
  (ADR-379) is announced into Docker's network, not the venue's. On Docker
  Desktop (macOS, Windows) there is no host networking to fall back on.
- No fault was found in how the image reads its settings
  (`MEZ_DATA_DIR`, `MEZ_LISTEN_ADDR`, `MEZ_TIMEZONE`). **The owner met "an
  env vars issue" not placed by this reading**: what was set and what was
  said is the first question below.

## The owner's, before Task 1
- **What happened on the MacBook**: the commands run (compose from the
  repository, or the image from ghcr.io), what the browser showed at
  `localhost:7777`, and what the environment variables' trouble was.
- **Which Macs**: Apple silicon only (as built now), or Intel too.
- **Signing.** Unsigned, macOS says the package "cannot be opened" until
  the person chooses Open Anyway in Privacy & Security, as SmartScreen
  warns of the Windows installer (ADR-265). Signed and notarized needs an
  Apple Developer membership (99 US dollars a year) and its certificate in
  the release's secrets. Recommended: unsigned first, said in the notes,
  as Windows was.
- **The wizard in a container** (Task 7): whether a browser that is not at
  loopback may make the venue when it holds the setup token (ADR-270),
  which only someone who can run a command in the container can read.
  Recommended: yes, in the container image alone, by a setting the image
  carries, the link got with `docker compose exec mez /mez setup-link`.

## Tasks

The Mac (1 to 6), then the container (7 to 9). Each is one session.

- [ ] **Task 1 - The Mac's shape, decided (an ADR, no code).** Where mez
  lives (`/Applications/mez.app`, the binary inside it), its data
  (`/Library/Application Support/mez`, not `./data`), who it runs as (an
  account of its own, as `NT SERVICE\mez` and systemd's `mez` are, not
  root), how it starts (a LaunchDaemon, `com.mezpos.mez`, `RunAtLoad` and
  `KeepAlive`, so it is up with nobody signed in), what the icon runs
  (`mez open`), how first run reaches the wizard (the setup link, which
  only the installer may read, ADR-270), how it is removed, and the
  answers to the owner's questions above. **Check:** the ADR, and this
  file's later tasks corrected to it.
- [ ] **Task 2 - A Mac's own data directory, and `mez service` under
  launchd.** `config.defaultDataDir` for darwin; `mez service install,
  uninstall, start, stop, status` on macOS (the service library has
  launchd; the account, the plist's restarts and the data directory's
  permissions are ours, as on Windows, ADR-264); `fsperm` for the
  account. **Check:** table-driven tests of the plist and the arguments;
  `GOOS=darwin go vet`; the walk is Task 6's, on a Mac.
- [ ] **Task 3 - `mez open` on a Mac.** As ADR-366 and ADR-731: the server
  asked, a stopped daemon started (by whom, Task 1 says), waited for, the
  till opened as an app window in Chrome or Edge where there is one and
  in the default browser where not, and a failure shown in a dialog, not
  printed. **Check:** `openCommand`'s tests with `goos: "darwin"`.
- [ ] **Task 4 - `mez.app` and the package.** `build/mac/`: the bundle
  (`Info.plist`, the icon from the mark), `pkgbuild` and `productbuild`
  scripts, a postinstall that makes the account, installs the daemon,
  starts it and opens the setup link as the person who ran it, and an
  uninstaller that keeps the data unless told twice, as the Windows one
  does. `make mac-package`, on a Mac. An Intel build if Task 1 says so.
  **Check:** the scripts linted (`shellcheck`, `plutil -lint` in the
  release job); the package made by the job in Task 5.
- [ ] **Task 5 - The release makes it.** A `mac` job in
  `.github/workflows/release.yml` on a macOS runner, after `binaries`,
  its package in the draft and the checksums; signed and notarized when
  the secrets are there, and the notes saying what macOS will say when
  they are not (`build/release.sh notes`). **Check:** a tag pushed to a
  fork or a dry run of the job; the package's payload listed.
- [ ] **Task 6 - The words, and the walk.** `deploy.md` "macOS",
  `README.md`'s table, `troubleshooting.md`, `releasing.md`. Then the
  human's, on the MacBook: the package from a draft release, the wizard,
  a sale, a restart with nobody signed in and a tablet reaching it, the
  icon, the uninstaller. **Check:** the walk, written into `KNOWN.md`.
- [ ] **Task 7 - A venue made in a container, in the browser.** As the
  owner answers above (an ADR amending ADR-266): the wizard answering a
  browser that holds the setup token where the image says its callers
  are never at loopback; the page that says "set up elsewhere" saying, in
  a container, how to get the link. **Check:** `internal/api`'s gate
  tests with the setting on and off (a relayed request, a proxy's headers
  and a caller with no token still refused); a walk through Docker.
- [ ] **Task 8 - The compose file from a release runs as downloaded.**
  `build/docker-compose.yml` names the release's image
  (`ghcr.io/mez-pos/mez:<version>`, written in by the release job) and
  has no `build:` block; building from source is a second file or a
  flag. The package made public is the owner's. **Check:** `docker
  compose config` on the released file; `deploy.md` "Docker" rewritten
  around `up`, then the link, with Docker Desktop on a Mac named.
- [ ] **Task 9 - A container tells devices an address they can reach.**
  A setting for the address the venue's devices open (the Mac's or the
  host's on the LAN), used by Pair a device and its QR codes in place of
  the container's own; `mez.local` said to be unavailable there.
  **Check:** `internal/api`'s address tests; the pairing screen walked in
  a lab with the setting.

## Done when
On a Mac that has never had mez: the package from the release is opened,
the wizard makes a venue, a bill is printed, the Mac is restarted and a
tablet reaches mez before anyone signs in, and the icon opens the till.
In Docker Desktop on a Mac: `docker compose up -d` with the released
file, the link, the wizard, and a tablet paired by scanning the code the
back office draws.
