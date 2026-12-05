# Build

Packaging and distribution inputs. Nothing here is imported by the Go module.
`make dist` cross-compiles the binaries; this directory is what wraps them.

| File | Status | What |
|---|---|---|
| `Dockerfile` | Here | Builds mez from source with the apps embedded, onto a distroless image (about 50 MB) running as a non-root user, data in `/data`, a backup's folder at `/backup` |
| `docker-compose.yml` | Here | The image with a named volume, a restart policy and the timezone; a backup's folder and a relay, each commented out |
| `mez.service` | Here | The systemd unit for Linux: its own user, `/var/lib/mez`, restarted if it falls over, allowed to write nowhere else |
| `relay.Dockerfile` | Here | The optional relay alone: one static binary with no frontends and no database, configured by `RELAY_*` variables (`relay help` lists them) |
| `relay/` | Here | Deploying the relay to a server behind Cloudflare: a script, compose file and Caddyfile ([`relay/README.md`](relay/README.md)) |
| `installer/mez.iss` | Here | The Windows installer (Inno Setup 6): `make dist && make installer`. `installer/mez.ico` is made from `web/shared/brand/mez-app-icon.svg` |
| `mac/` | Here | The Mac's package (ADR-732): `mez.app`'s `Info.plist`, `mez-open` (its executable, which runs `mez open`) and `mez.icns`; the package's `scripts/` (`preinstall`, `postinstall`), `uninstall.sh`, `newsyslog.conf`, `component.plist`, `distribution.xml` and its `resources/`. `make dist && make mac-package` on a Mac runs `mac/package.sh`. `mac/check-install.sh` installs a package, kills, upgrades and uninstalls it, and checks each (ADR-737): CI and the release run it on a macOS runner (`.github/workflows/mac.yml`), never on a venue's Mac. `mac/mez.icns` is `mac/icon.svg` (the app icon on Apple's grid, its body 824 of 1024 pixels) drawn at 16 to 1024 pixels; on a Mac, render the SVG to a 1024-pixel PNG, make the smaller ones with `sips -z`, and join them with `iconutil -c icns` |
| `get-shellcheck.sh` | Here | Installs the shellcheck `make check` pins, checked against the SHA-256 its release lists, into `bin/` |
| `release.sh` | Here | A release's checksums and its notes: `sh build/release.sh notes v0.1.0`. Run by `.github/workflows/release.yml` on a tag ([`docs/releasing.md`](../docs/releasing.md)) |

Build the image from the repository root, since the build needs the whole
source tree:

```sh
docker compose -f build/docker-compose.yml build
```

[`docs/deploy.md`](../docs/deploy.md#docker) covers setup, running, backups
and putting it behind a domain.
