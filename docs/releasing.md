# Releasing mez

For whoever makes a release. A venue owner wants [`deploy.md`](deploy.md).

A release is a tag. Pushing a tag like `v0.1.0` runs
[`.github/workflows/release.yml`](../.github/workflows/release.yml), which
makes everything and leaves it as a **draft**. Nothing is announced and
nothing is "latest" until you have read the draft and published it.

## Download a test build

Pull requests and pushes to `main` run CI. To build a branch manually,
choose **Actions → CI → Run workflow** and select the branch. Open the
run summary and download the ZIP you need under **Artifacts**. Extract
it before running the app. CI keeps builds for seven days.

| Artifact | Contents |
| --- | --- |
| `windows-amd64` | Standalone Windows x64 server with the web apps embedded |
| `installer` | Windows x64 setup executable for the same server |
| `android-debug` | Debug APK for a test tablet, with POS or kitchen selected at pairing |

Use a test device for the APK. CI uses a temporary debug signing key,
so installing another build may require uninstalling the previous app
and losing its local pairing. CI never uses the production signing key
or embeds the debug APK in the Windows server. For a venue, use the
tagged release process below.

## Before the tag

1. `main` is green: the CI run for the commit you mean to tag has passed.
2. [`STATE.md`](STATE.md) and [`KNOWN.md`](KNOWN.md) say what is not done.
   A release does not need them empty. It needs them true.
3. Run the Windows installer once on a spare machine, from `make dist &&
   make installer`: install, go through the setup wizard, make a sale,
   uninstall. The workflow compiles the installer; it does not run it.
   The Mac's package is installed by CI on a macOS runner at every run
   (`mac.yml`, ADR-737), so a green `main` has installed, restarted,
   upgraded and removed it; what a runner cannot do is a person's: open
   it on a Mac from the draft (Open Anyway), go through the wizard in the
   browser it opens, make a sale.
4. See what the notes will say:

   ```sh
   git tag v0.1.0            # locally, not pushed yet
   sh build/release.sh notes v0.1.0
   ```

   The notes are the commit subjects since the last tag. If one of them
   would mean nothing to an owner, that is fixed in the draft afterwards,
   by hand, not by rewriting history.

## The tablet app's key

Made once, by you, and never put in the repository (ADR-421). Every
tablet that installs the app trusts this key from then on: lose it, and
each one must uninstall the app and pair again; let it out, and someone
else can make an "update" a tablet would take.

**mez's was made on 2026-11-02** and is kept by the maintainer, outside
the repository: the keystore and its password backed up apart from each
other. Its fingerprint is public, and is how anyone checks that a package
is mez's. As `keytool -list -v` writes it, the form
`MEZ_ANDROID_KEY_SHA256` takes:

```
B0:41:3B:53:E5:BA:B5:1A:88:7E:A7:E3:3C:4E:22:1D:93:B1:29:3B:25:05:0F:F4:38:0B:F1:04:E0:8C:32:48
```

and as `apksigner verify --print-certs mez.apk` prints it, on its
`SHA-256 digest` line:

```
b0413b53e5bab51a887ea7e33c4e221d93b1293b25050ff4380bf104e08c3248
```

For another fork, or if this one is ever lost, a key is made like this:

```sh
keytool -genkeypair -keystore mez-release.jks -storetype PKCS12 \
  -alias mez -keyalg RSA -keysize 4096 -validity 10000 \
  -dname "CN=mez, O=mez-pos"
```

`keytool` (in any JDK) asks for a password, which a PKCS12 keystore uses
for the key as well. Back up `mez-release.jks` and its password, apart,
where the venue's backups go. Then, in the repository's **Settings**,
**Secrets and variables**, **Actions**, add four repository secrets:

| Secret | What |
|---|---|
| `MEZ_ANDROID_KEYSTORE_BASE64` | The keystore as base64: `base64 -w0 mez-release.jks`, or on Windows `[Convert]::ToBase64String([IO.File]::ReadAllBytes("mez-release.jks"))` |
| `MEZ_ANDROID_KEYSTORE_PASSWORD` | Its password |
| `MEZ_ANDROID_KEY_ALIAS` | `mez` |
| `MEZ_ANDROID_KEY_PASSWORD` | The key's password: the keystore's, for PKCS12 |

And one repository **variable** (the same page, **Variables**; it is not a
secret), `MEZ_ANDROID_KEY_SHA256`: the key's fingerprint, the `SHA256:`
line of `keytool -list -v -keystore mez-release.jks -alias mez`. The
release checks the package's signer against it and stops if they differ:
a wrong keystore in the secrets would otherwise make an app that no tablet
already holding the real one can update to. A key with no fingerprint
named stops the release too.

Without `MEZ_ANDROID_KEYSTORE_BASE64` a release is made without the app,
the run shows a warning, and the notes say "This release carries no
tablet app". To build it signed on your own PC: the same four names as
environment variables, `MEZ_ANDROID_KEYSTORE` the keystore's full path
in place of the base64, `MEZ_ANDROID_KEY_SHA256` if you want the same
check, then `make android-release`, and `make build` or `make dist` carry
what it made. Gradle keeps the passwords, encrypted, in its configuration
cache under `android-app/.gradle`. The app's version code is the build
number, the commit count of `main` (ADR-410), so a release is tagged on
`main` and from a full clone: `make android-release` refuses a shallow
one. Never a package signed with any other
key: a tablet that installed one could not take the real one without
uninstalling it. Before Google's developer verification reaches India
(2027 at the earliest), register as a developer ($25), naming the app's
id, `com.mezpos.meztablet`, and this key.

## The tablet app at a venue

A release's PC carries its app and serves it (ADR-421), and the tablets
update from it (ADR-422): an ordinary tablet offers the update at a quiet
moment and Android asks the person to confirm; a kiosk installs it by
itself after ten quiet minutes. So:

- **The version code only grows.** A tablet takes a higher one and
  ignores the rest: tag on `main`, from a full clone, as above. A PC
  restored to an older mez serves an older app, which its tablets keep
  ignoring until the PC is updated again.
- **Only this key.** A package signed by any other key is never offered
  to a tablet that has this one, and Android would refuse it.
- **The release's `mez_<version>_android.apk` is that same package**
  (ADR-747), for a tablet that cannot fetch it from its PC. It is not
  CI's `android-debug`, which is signed by a throwaway key and is for a
  test tablet only.
- **One release behind is the usual case.** Before publishing a release
  that carries the app, install its installer on a spare PC and let a
  tablet running the last release's app take the new one from it: the
  offer, Android's confirmation, the till again, still paired.
  [`hardware.md`](hardware.md#updates) says what a venue sees.

## The tag

```sh
git tag -a v0.2.0-beta.2 -m "mez v0.2.0-beta.2: what it is, in one line"
git push origin v0.2.0-beta.2
```

The rules (ADR-410):

- **Versions are SemVer**: `v` and three numbers, with `-alpha.N`,
  `-beta.N` or `-rc.N` before a release. A tag with a hyphen is marked a
  pre-release. Alpha is what only you run, beta what a venue you can stand
  beside runs, `v1.0.0` when ADR-380's conditions are met.
- **A tag is a build that leaves your PC**: an installer given to a venue,
  or a release. Annotated (`-a`), on a commit whose CI passed. Once pushed
  or installed it is never moved or deleted; a wrong one is replaced by the
  next. Phases are not tagged.
- **The build's name** is `git describe`, which the Makefile stamps into
  `mez version` and the file names: `v0.2.0-beta.1-34-g161c1363` is 34
  commits after `v0.2.0-beta.1`, at commit `161c1363`, and `-dirty` if the
  tree had changes.
- **The build number** is the commit count of `main`,
  `git rev-list --count HEAD`. It only grows while `main` is never
  force-pushed or rewritten. The Android app uses it as its `versionCode`
  and `git describe` as its `versionName`, so a tablet's app and its PC
  are named by the same tag.
- **A commit subject is under 72 characters.** The notes below are made
  from the subjects.

| Tag | Where | What |
|---|---|---|
| `v0.1.0-alpha.1` | gone | Lost in the history rewrite of 2026-10-20; not made again |
| `v0.1.0-alpha.2` to `.4` | GitHub | 2026-10-07 and 08, plain tags |
| `v0.2.0-beta.1` | GitHub | 2026-10-26, the first beta (ADR-380) |
| `v0.2.0-beta.2` | GitHub | 2026-11-02, Phase 17; the workflow's first run. A draft until the venue's walk passes on its installer |
| `v0.2.0-beta.3` | GitHub | 2026-11-12, Phase 19. Its run stopped at the tablet app: build-tools 37 names a package's signer `V2 Signer:`, so the key's check read nothing and refused. No files, no draft; replaced by beta.4 |
| `v0.2.0-beta.4` | GitHub | 2026-11-12, Phase 19 and the fixes after it, the first release carrying the signed tablet app. A draft until the owner publishes it |
| `v0.2.0-beta.5` | GitHub | 2026-12-04, Phase 20 (tested as a cafe uses it) and Tasks 68 to 73, at `ad0c3f83`. Its database (schema version 90) must never be opened by beta.4 or older, which cannot tell a newer one and would misread it (ADR-552, 4); `mez go-back` is the way back. A draft until the owner publishes it |
| `v0.2.0-beta.6` | GitHub | 2026-12-06, Phase 21 (mez on a Mac, a venue made in a container) and Task 74, at `deb2ea89`, for the walk on a Mac (6b). The first carrying the Mac's package and a compose file that runs as downloaded. A draft until the owner publishes it |
| `v0.2.0-beta.7` | GitHub | 2027-01-02, Phase 21's kitchen board and Tasks 10 to 33, at `17d828f2`, for a service on the venue's own kitchen screen. The first listing the tablet app as a file (ADR-747). Its database is schema version 91: an older mez refuses it, and `mez go-back` is the way back. A draft until the owner publishes it |

## What the workflow does

| Job | Makes |
|---|---|
| make check | Nothing. It runs `make build-web`, `make check` and `make vuln`, and stops the release if any fails: `make vuln` is a Go advisory the code can reach, on any system a release is built for (ADR-555). |
| tablet app | `make android-release`: the Android app, signed with the key above, for the binaries and the image to carry (ADR-421). Nothing without the key. |
| binaries | `make dist`: Windows, Linux amd64 and arm64, macOS arm64 and amd64, each carrying the tablet app when there is one, and that app beside them as `mez_<version>_android.apk` (ADR-747) |
| Windows installer | `mez_<version>_windows_amd64_setup.exe`, on a Windows runner with Inno Setup |
| Mac package | `mez_<version>_macos.pkg`, on a macOS runner (`mac.yml`, ADR-737): the two Mac binaries joined into one and signed ad hoc, packaged, then installed, killed, installed over and removed on the runner by `build/mac/check-install.sh`. The draft waits for it |
| Docker image | `ghcr.io/mez-pos/mez:<version>` for amd64 and arm64, carrying the tablet app when there is one. Pushed at once. |
| draft release | The files above, `mez.service`, `docker-compose.yml` with this version's image written in (`build/release.sh compose`, then `docker compose config` on it; ADR-740), `mez_<version>_checksums.txt`, and the notes |

The image is the one thing that is public before you publish: it is pushed
under its version and never as `latest`, so nobody gets it without asking
for it by number.

Run again for the same tag (re-run the workflow), it replaces the files on
the draft that is there. A job that failed alone is run again by itself
(`gh run rerun <id> --failed`) within seven days, while the binaries it
was given are kept: a macOS runner that fails holds the whole draft, the
Windows and Linux files with it, until it passes (ADR-737).

## After it has run

1. Open the draft under **Releases**. Read the notes. Edit them.
2. Download the installer, the Mac package and the checksums file and
   check them against it, as the notes tell an owner to (`shasum -a 256`
   on a Mac).
3. The first time only: the image's package on GitHub starts private. Make
   it public under the repository's **Packages**, or `docker pull` asks
   for a login, and the release's `docker-compose.yml` says `unauthorized`
   at `docker compose up` (seen 2026-12-06 for `0.2.0-beta.5`, still
   private).
4. **Publish**.

## Taking one back

A release that is wrong is replaced by the next one, not deleted: venues
may already be running it. Say so at the top of its notes, and make the
fix `v0.1.1`. Delete a tag only if its draft was never published.

## What is not here

- **Signing.** The installer is not signed (ADR-265), so Windows warns.
  The notes say so and give the checksum to check instead. With a
  certificate: `MEZ_SIGNTOOL` for `make installer`, and a signing step in
  the workflow, neither of which exists yet.
- **macOS signing and notarisation.** The Mac's package is not signed or
  notarized (ADR-732, 2), so macOS refuses it until **Open Anyway**; the
  notes say so and give the checksum. Its binary is signed ad hoc, which
  Apple silicon asks of anything it runs, and no more. With an Apple
  Developer ID in the release's secrets the Mac job would sign the binary
  and the package and send the package to Apple's notary; none of that
  exists yet.
- **The relay.** It is deployed from source by
  [`build/relay/`](../build/relay/README.md), not released as a binary.
- **A changelog file.** The notes on each release are the changelog.

## What has and has not been run

Written on 2026-10-07. On the developer's PC: `make dist` for all four
platforms, `make installer`, the checksums over them and their checking
with `sha256sum -c`, the notes against two test tags in a scratch clone,
the image built for amd64 and arm64 with the arm64 one run, and the
workflow through `actionlint`. **The workflow itself has never run**: no
tag has been pushed, so the Windows runner's Inno Setup, the push to
`ghcr.io` and the making of the draft are as written and not as seen. Expect
the first release to need a second try.

On 2026-11-02 (Phase 18 Task 7b): `make android-release` with a throwaway
key on the developer's PC, the package checked with `apksigner` and
`aapt2`, the fingerprint check stopping another key's package, and `make
dist` carrying it. The workflow's tablet app job, the
secrets and the image carrying the app are as written, not as seen, and
`actionlint` was not run on them.

On 2026-11-02, once the real key was made: `make android-release` with
it on the developer's PC (version code 521, the signer `CN=mez, O=mez-pos`
with the fingerprint above), `make dist` carrying it and `make installer`
from that. The updates (Phase 18 Task 8, ADR-422) were walked on an
emulator with packages signed by throwaway keys, not this one. The
workflow has not yet run with the secrets: until they are set, a release
carries no app.

On 2026-11-12 the four secrets and the variable were set on GitHub (ADR-536).
`v0.2.0-beta.3`'s run built and signed the app, then stopped at the key's
check: the runner's build-tools 37.0.0 writes `V2 Signer: certificate SHA-256
digest:` where 36 wrote `Signer #1 certificate SHA-256 digest:`. The check now
reads every signer's digest, whatever it is called, and asks that each be the
tablets' key; run on the developer's PC with build-tools 37.0.0 and the real
key, it passed (version code 665). `v0.2.0-beta.4`'s run then went through:
the app signed and checked (version code 666), the four binaries carrying it,
the Windows installer, the image pushed as `ghcr.io/mez-pos/mez:0.2.0-beta.4`
and the draft with its files; the installer and the Linux binary checked
against the checksums file. The image's package is still private: an
anonymous pull is refused until it is made public, as the first time asks.

On 2026-12-04, `v0.2.0-beta.5`. `main` had not been pushed since beta.4,
254 commits, so their first CI run on Linux was this release's: it found a
test working out Windows' data folder with Linux's separator (Phase 20
Task 31a's, `df293abd`) and a backup test whose wait was shorter than a
new drive takes to be found on Linux (`ad0c3f83`), and once a plugin the
Gradle Plugin Portal would not serve for a while (it served it again, with
nothing changed). The tag went on `ad0c3f83`, its CI green; the run went
through every job: the app signed and checked, the four binaries, the
installer, the image pushed as `ghcr.io/mez-pos/mez:0.2.0-beta.5`, and the
draft. The installer and the Windows and Linux binaries were downloaded
and checked against the checksums file, and the Windows binary said `mez
v0.2.0-beta.5` at `ad0c3f83`. The notes were cut to a summary by hand.
**Push `main` as you go**: a release should not be the first time a month
of commits meets Linux.

On 2026-12-05 (Phase 21 Task 5, ADR-737): `mac.yml`, the Mac package's job,
green on a branch by `workflow_dispatch` and then on `main` in every CI
run, building the two Mac binaries itself. The release calls the same
workflow with the tag's `binaries` artifact and the tag's name: those two
are first run at the next tag, and the notes' Mac lines are first seen in
a draft then.

On 2026-12-06, `v0.2.0-beta.6`, at `deb2ea89`, its CI green, pushed at
the owner's word for the walk on a Mac. Every job went through the first
time: the Mac package's job with the tag's binaries and name (ADR-737),
and the draft's compose step (ADR-740), whose `docker-compose.yml` names
`ghcr.io/mez-pos/mez:0.2.0-beta.6`. The compose file, the Mac package,
the installer and the Windows and Linux binaries were downloaded and
checked against the checksums file, and the Windows binary said `mez
v0.2.0-beta.6` at `deb2ea89`. The notes were cut to a summary by hand.
An anonymous request for the image still says `unauthorized`: the
package is private until the owner makes it public.

On 2027-01-02, `v0.2.0-beta.7`, at `17d828f2`, pushed at the owner's word.
CI on that commit had failed first with nothing wrong in it: GitHub had no
macOS runner to give for fifteen minutes ("The job was not acquired by
Runner"), and the job run again by itself (`gh run rerun <id> --failed`)
passed. Every job of the release went through the first time, the Windows
installer's shared workflow (`windows.yml`) with a tag's binaries and the
tablet app's own file (ADR-747) among them. The compose file, the Mac
package, the installer, the Windows and Linux amd64 binaries and the app
were downloaded and checked against the checksums file; the Windows binary
said `mez v0.2.0-beta.7` at `17d828f2`, and the app is version code 990,
signed by the key above. The installer was not run. The notes were cut to a
summary by hand. The image's package is still private.
