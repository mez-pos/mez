# Architecture

## The shape

```
                          ┌──────────────────────────────┐
                          │  relay.<domain>  (optional)  │
                          │  stateless, routes by venue  │
                          └──────────────┬───────────────┘
                                         │  outbound WSS, initiated by venue
                                         │
┌────────────────────────────────────────┴─────────────────────────────┐
│  VENUE PC  —  mez.exe  (Windows Service)                         │
│                                                                      │
│   HTTP + WebSocket on :7777        SQLite (WAL)  ──> Litestream ──>  │
│   embedded SPA bundles             the source of truth       backup  │
│   ESC/POS print queue                                                │
└───────┬───────────────┬───────────────┬──────────────────────────────┘
        │ LAN           │ LAN           │ TCP:9100
   Terminal         Kitchen         Thermal printers
   (kiosk browser)  display          + cash drawer
```

## The one rule everything follows

**The venue's machine owns the data.** Every other device is a client. There is
no sync engine, no CRDT, no conflict resolution, because there is only ever one
writer. Offline is the default state, not a degraded mode.

The consequence: `mez.exe` on a counter PC and the same binary in Docker on
a VPS are the same artifact. Windows install and self-host are not two products.

## Stack

| Layer | Choice |
|---|---|
| Server | Go 1.26+ (the toolchain line in `go.mod` names the patch release), single static binary, `CGO_ENABLED=0` |
| Database | SQLite, WAL mode, `modernc.org/sqlite` |
| Queries | `sqlc` — SQL in, type-safe Go out |
| Migrations | `goose`, embedded via `embed.FS` |
| HTTP | stdlib `net/http` + `ServeMux` (Go 1.22 routing) |
| Realtime | `github.com/coder/websocket` |
| Frontend | React 18 + TypeScript + Vite + Tailwind (guest renders through `preact/compat`, ADR-064) |
| UI shell | Edge/Chrome `--app=`, a kiosk if asked for (ADR-007, ADR-272) |
| Types | Go structs → TypeScript, generated at build |
| Printing | ESC/POS over TCP:9100; Windows RAW spooler fallback |
| Backup | Litestream → S3 / R2 / local folder |
| Service | `kardianos/service` for Windows Service registration |
| Installer | Inno Setup |

## Process layout

One process. Inside it:

- **HTTP server** — API, static SPA bundles, WebSocket upgrade
- **Hub** — fan-out of domain events to subscribed devices
- **Print queue worker** — durable, retries, survives restart
- **Tunnel client** — outbound connection to the relay, reconnects with backoff
- **Backup**: Litestream, in the process, copying the database as it is written (ADR-273)

No external message broker. No Redis. Goroutines and channels are enough at this
scale, and every extra service is a support ticket from a cafe owner.

## Repository layout

```
/cmd
  mez/              the server and its commands (setup, pair, restore, service ...)
  relay/            the optional cloud relay
/internal
  config/           env + file config, sane defaults
  logging/          slog setup, rotating file log        (added: ADR-020)
  db/               sqlc output, migrations, connection setup
  domain/           PURE GO. no http, no sql. events, projections, money, tax
  service/          application services, one package per capability
  api/              http handlers, request/response types
  auth/             devices, pairing, staff PINs, permissions
  hub/              websocket fan-out
  device/           escpos, the print queue, printer discovery
  backup/           Litestream as a library; restore
  gateway/          payment gateways for guests paying online
  tunnel/           relay client
  relay/            the relay, and the wire format it shares with tunnel
  winsvc/           windows service wrapper              (ADR-142)
/web                embed.go + placeholder bundles     (ADR-025)
  terminal/         staff SPA        (React, Tailwind, shadcn ok)
  backoffice/       owner SPA        (React, Tailwind, shadcn ok)
  guest/            guest SPA        (React source on preact/compat, Tailwind, NO shadcn, <60KB gz)
  shared/           what the three have in common, and the generated API types
/docs
/build              inno setup, docker, the systemd unit, the relay's deployment
```

`internal/domain` must import nothing from `internal/db` or `internal/api`.
That boundary is what makes the money logic testable and reviewable.

## Three bundles, not one

The terminal and back office run on a machine in the building and can afford to
be fat. The guest app runs on a stranger's phone on 3G in a basement. Separate
Vite builds, separate budgets. Never let a shared component library drag shadcn
into the guest bundle.

## Realtime

WebSocket per device. On connect, the client sends its last seen event sequence
number; the server replays the gap from SQLite then streams live. This makes a
dropped wifi connection on a kitchen tablet a non-event.

Message envelope: `{ seq, type, venue_id, payload }`. Types mirror domain
events.

## The relay, in detail

The relay stores nothing. On startup the venue server dials
`wss://relay.<domain>/agent` with a venue key. The relay maps
`venue_id → open socket`. A guest hitting `<venue>.<domain>/order/t/<code>`
names the venue by its hostname (ADR-203); the relay forwards the HTTP request
as a framed message down the socket, and streams the response back.

Self-hosters can run their own relay, or point `cloudflared` at their machine
and skip it entirely. This is deliberate — the POS must be fully functional with
zero dependency on any service you operate.

## Security posture

- LAN is treated as semi-trusted. Every device pairs once with a code, gets a
  long-lived device token, and every request is authenticated.
- Staff PINs are short by necessity. Rate-limit hard, lock after failures, and
  store as Argon2id — never as plain or fast hashes.
- The guest surface is anonymous and rate-limited per table.
- Prices, tax settings and void history are behind their own permissions
  (menu.edit, settings.edit, the manager overrides), which in practice only
  back office roles hold. The check is the permission, not the kind of
  device: a terminal paired as a till cannot reach them by being a till, and
  a line rung up at a till is priced from the menu on the server, never from
  what the till sent.

## What we are deliberately not doing

No microservices. No Kubernetes. No GraphQL. No ORM. No state management library
beyond React Query plus local component state. Every one of those would add
operational or cognitive cost that a cafe POS does not repay.
