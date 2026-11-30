// The simulation's client: plain HTTP against a running venue, as its devices
// speak to it, and what it learns kept in <venue folder>/state.json.
//
// The venue folder is the one venue.mjs made. It is named by MEZ_SIM_DIR, or
// given to useVenue() before anything else is called. It holds:
//   state.json  device tokens, staff ids and PINs, table ids and codes, menu ids
//   clock.txt   seconds the venue's clock is ahead of the PC's (ADR-538)
//   venue/      the data directory mez runs on
//   prints/     what the stand-in printers were sent
//   logs/       the server's log and the simulation's own
import fs from "node:fs";
import path from "node:path";
import crypto from "node:crypto";

// What the scripts share. `state` is one object for the life of the process,
// filled by useVenue(); ROOT and BASE are live bindings, set there too.
export const state = {};
export let ROOT = "";
export let BASE = "";

// useVenue points the client at a venue folder and reads its state, if it
// has one yet. venue.mjs calls it with fresh: true on a folder it is making.
export function useVenue(dir, { fresh = false } = {}) {
  if (!dir) throw new Error("no venue folder: set MEZ_SIM_DIR to the folder venue.mjs made, or pass one");
  ROOT = path.resolve(dir);
  for (const k of Object.keys(state)) delete state[k];
  const file = path.join(ROOT, "state.json");
  if (!fresh) {
    if (!fs.existsSync(file)) throw new Error(`${file} is not there: make the venue first (node build/dev/sim/venue.mjs)`);
    Object.assign(state, JSON.parse(fs.readFileSync(file, "utf8")));
  }
  BASE = state.base || "";
  return state;
}
export function setBase(base) { state.base = base; BASE = base; }
export const save = () => fs.writeFileSync(path.join(ROOT, "state.json"), JSON.stringify(state, null, 1));

if (process.env.MEZ_SIM_DIR) useVenue(process.env.MEZ_SIM_DIR);

export const INR = (minor) => ({ minor, currency: "INR" });
// money is an amount in the venue's own currency: state.currency, which a
// venue in pounds or dollars sets, and INR when it is not set.
export const money = (minor) => ({ minor, currency: state.currency || "INR" });
export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// csvRows reads a file the server wrote as a spreadsheet does: a row to a
// line, a cell in quotes whole (a buyer's name may hold a comma), a doubled
// quote one quote. A check finds a column by its heading, never by its
// place or by how a row ends: a file's new column goes last (ADR-482).
export function csvRows(text) {
  return text.replace(/^﻿/, "").trim().split(/\r?\n/).map((line) => {
    const out = [];
    let cur = "", quoted = false;
    for (let i = 0; i < line.length; i++) {
      const ch = line[i];
      if (quoted) {
        if (ch === '"' && line[i + 1] === '"') { cur += '"'; i++; } else if (ch === '"') quoted = false; else cur += ch;
      } else if (ch === '"') quoted = true;
      else if (ch === ",") { out.push(cur); cur = ""; } else cur += ch;
    }
    out.push(cur);
    return out;
  });
}

// Everything the simulation found, in the audit's shape: an id the known list
// can name, a severity, and what was seen.
export const log = [];
export const findings = [];
// echo: each finding and scenario is said as it comes (the checks' own tests
// turn it off); notes: what a day noted along the way, also kept in its log.
export const options = { echo: true, notes: true };
export function finding(id, sev, text) { findings.push({ id, sev, text }); if (options.echo) console.log(`!! ${id} [${sev}] ${text}`); }

// A request with no answer in this long is the server stuck, and thrown, so a
// run ends with a finding (SCENARIO) and not a hang. The slowest the audit
// saw was under a second.
const REQUEST_TIMEOUT_MS = 30_000;

// One request. Returns {status, json, text, code}. Never throws on an HTTP
// error; throws when no answer comes.
export async function http(method, p, { device, session, body, headers = {}, raw, key } = {}) {
  if (!BASE) throw new Error("the client has no venue address: useVenue() first, and the server started");
  const h = { ...headers };
  if (device) h["Authorization"] = "Bearer " + (state.devices?.[device]?.token || device);
  if (session) h["X-Staff-Token"] = session;
  if (key !== false && method !== "GET" && !h["Idempotency-Key"]) h["Idempotency-Key"] = key || crypto.randomUUID();
  let payload;
  if (raw !== undefined) payload = raw;
  else if (body !== undefined) { payload = JSON.stringify(body); h["Content-Type"] = h["Content-Type"] || "application/json"; }
  const t0 = performance.now();
  let r;
  try {
    r = await fetch(BASE + p, { method, headers: h, body: payload, signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS) });
  } catch (e) {
    if (e.name !== "TimeoutError") throw e;
    throw new Error(`${method} ${p}: no answer in ${REQUEST_TIMEOUT_MS / 1000}s`);
  }
  const text = await r.text();
  let json;
  try { json = JSON.parse(text); } catch { /* not JSON: kept as text */ }
  const ms = Math.round(performance.now() - t0);
  // at is when it was sent (performance.now()): what the soak times a pay
  // heard on the stream from (Task 61).
  log.push({ method, path: p, status: r.status, ms, at: t0 });
  if (r.status < 300) noteOrders(json);
  return { status: r.status, json, text: json ? undefined : text, ms, code: json?.error?.code, headers: r.headers };
}

// Each bill the venue answers with, kept as the simulation's own count of
// what no backup holds (ADR-557, ADR-561): when it was opened, and each
// invoice it has. The venue never backs up, so every one is at risk.
function noteOrders(json) {
  if (!json || typeof json !== "object") return;
  const orders = [];
  if (json.order && typeof json.order === "object") orders.push(json.order);
  if (Array.isArray(json.orders)) orders.push(...json.orders);
  if (typeof json.id === "string" && json.opened_at) orders.push(json);
  for (const o of orders) {
    if (typeof o?.id !== "string" || !o.opened_at) continue;
    const seen = (state.seen ??= { orders: {}, invoices: {} });
    seen.orders[o.id] ??= o.opened_at;
    for (const inv of o.invoices ?? []) if (inv?.invoice_no) seen.invoices[inv.invoice_no] = true;
  }
}

// A bill's trading day by the simulation's own rule: the venue's clock
// (IST, +05:30) four hours back, as the trading day turns at 04:00.
export const billDay = (iso) => new Date(new Date(iso).getTime() + 5.5 * 3600e3 - 4 * 3600e3).toISOString().slice(0, 10);

// What no backup holds, by the bills seen: the trading days with one, and their invoices.
export function seenAtRisk() {
  const days = new Set(Object.values(state.seen?.orders ?? {}).map(billDay));
  return { days: days.size, invoices: Object.keys(state.seen?.invoices ?? {}).length };
}

// A signed-in member of staff on a device.
export class Actor {
  constructor(name, device) { this.name = name; this.device = device; this.person = state.staff[name]; this.token = null; }
  async signIn() {
    const r = await http("POST", "/api/v1/sessions", { device: this.device, body: { staff_id: this.person.id, pin: this.person.pin } });
    if (r.status !== 201) throw new Error(`sign in ${this.name} on ${this.device}: ${r.status} ${JSON.stringify(r.json)}`);
    this.token = r.json.token; this.permissions = r.json.permissions;
    return this;
  }
  req(method, p, body, opts = {}) { return http(method, p, { device: this.device, session: this.token, body, ...opts }); }
  get(p) { return this.req("GET", p); }
  post(p, body, opts) { return this.req("POST", p, body, opts); }
  put(p, body, opts) { return this.req("PUT", p, body, opts); }
  // A CSV upload, as the back office's imports send one.
  csv(p, text) { return this.req("POST", p, undefined, { raw: text, headers: { "Content-Type": "text/csv" } }); }
  // must(): the call is expected to succeed; a failure is thrown with what came back.
  async must(method, p, body, opts) {
    const r = await this.req(method, p, body, opts);
    if (r.status >= 300) throw new Error(`${this.name} ${method} ${p} -> ${r.status} ${JSON.stringify(r.json || r.text).slice(0, 400)}`);
    return r.json;
  }
}
export const override = (name) => ({ authorised_by: state.staff[name].id, pin: state.staff[name].pin });

// A day is a list of scenarios. One that throws is a finding of its own,
// SCENARIO: the script broke, and the known list never names that.
export async function scenario(name, fn) {
  if (options.echo) console.log("== " + name);
  try { await fn(); } catch (e) { finding("SCENARIO", "??", `${name}: ${String(e.stack || e).slice(0, 600)}`); }
}
// expectStatus: the answer is this status (and code, when one is named).
export function expectStatus(r, status, code, id, sev, text) {
  const ok = r.status === status && (!code || r.code === code);
  if (!ok) finding(id, sev, `${text}: expected ${status} ${code || ""}, got ${r.status} ${r.code || ""} ${r.json?.error?.message || ""}`);
  return ok;
}

export function assert(cond, id, sev, text) { if (!cond) finding(id, sev, text); return cond; }
export function eq(actual, expected, id, sev, text) {
  if (actual !== expected) finding(id, sev, `${text}: expected ${expected}, got ${actual}`);
  return actual === expected;
}
export const rupees = (minor) => (minor < 0 ? "-" : "") + "Rs " + (Math.abs(minor) / 100).toFixed(2);

// ---- The venue's clock (ADR-538) ---------------------------------------------
// clock.txt holds whole seconds ahead of the PC's clock. The server reads it
// at most every 100 ms and never lets it go back, so a script only moves it
// forward and waits for the server to have seen the move.
const clockFile = () => path.join(ROOT, "clock.txt");
// clockOffset reads the file as the server does: whole seconds, or it throws.
// Read as 0, an empty file would have the next move written behind the
// venue's clock, and refused by the server while the script thought it moved.
export function clockOffset() {
  const raw = fs.readFileSync(clockFile(), "utf8").trim();
  if (!/^-?\d+$/.test(raw)) throw new Error(`${clockFile()} holds ${JSON.stringify(raw)}, not whole seconds`);
  return Number(raw);
}
export function venueNow() { return new Date(Date.now() + clockOffset() * 1000); }

// The whole file at once, by rename, so the server never reads it halfway.
// On Windows a rename over a file being read is refused for a moment: tried
// again, then written in place, which the server also survives.
export function writeClock(seconds, file = clockFile()) {
  if (!Number.isFinite(seconds)) throw new Error(`the venue's clock is whole seconds, not ${seconds}`);
  const tmp = file + ".new";
  fs.writeFileSync(tmp, String(Math.round(seconds)));
  for (let i = 0; i < 50; i++) {
    try { fs.renameSync(tmp, file); return; } catch (e) {
      if (!["EPERM", "EBUSY", "EACCES"].includes(e.code)) throw e;
      Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 5);
    }
  }
  fs.writeFileSync(file, String(Math.round(seconds)));
  fs.rmSync(tmp, { force: true });
}

// The offset that makes the venue's clock read an IST wall time,
// "2026-11-16 08:00", now.
export function offsetForIST(ist) {
  const want = Date.parse(ist.replace(" ", "T") + ":00+05:30");
  if (Number.isNaN(want)) throw new Error(`not a time: ${ist} (want "YYYY-MM-DD HH:MM", IST)`);
  return Math.round((want - Date.now()) / 1000);
}

// Set the venue's clock to an IST wall time. A time the venue passed less
// than a minute ago (set twice, or set after a few seconds' work) is where
// the clock already is, and said so; one further back is refused here, as
// the server would refuse it.
export async function setClock(ist) {
  const next = offsetForIST(ist), now = clockOffset();
  if (next < now) {
    if (now - next <= 60) {
      if (options.echo) console.log(`   the venue's clock is already ${now - next}s past ${ist}: left where it is`);
      return;
    }
    throw new Error(`the venue's clock does not go back: ${ist} is before ${venueNow().toISOString()}`);
  }
  writeClock(next);
  await seen(next);
}
export async function advance(seconds) {
  if (!Number.isFinite(seconds) || seconds < 0) throw new Error(`the venue's clock moves forward by whole seconds, not ${seconds}`);
  const next = clockOffset() + seconds;
  writeClock(next);
  await seen(next);
}

// seen waits until the server's clock reads the offset just written, from its
// health answer (started_at and uptime_seconds are both on the moved clock,
// to the second). With no server running, a wait longer than its re-read.
async function seen(offset) {
  const want = Date.now() + offset * 1000;
  if (!BASE) return sleep(250);
  const until = Date.now() + 5000;
  for (;;) {
    try {
      const h = await (await fetch(BASE + "/api/v1/health", { signal: AbortSignal.timeout(1000) })).json();
      if (Date.parse(h.started_at) + h.uptime_seconds * 1000 >= want - 1500) return;
    } catch {
      return sleep(250); // no server answering: nothing to wait for
    }
    if (Date.now() > until) throw new Error(`the server did not take the venue's clock within 5s: is it a sim build, reading ${clockFile()}?`);
    await sleep(50);
  }
}

// ---- A GSTIN with its real check digit ---------------------------------------
export function gstin(first14) {
  const A = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ";
  let sum = 0;
  [...first14].forEach((c, i) => { const p = A.indexOf(c) * (i % 2 === 0 ? 1 : 2); sum += Math.floor(p / 36) + (p % 36); });
  return first14 + A[(36 - (sum % 36)) % 36];
}
