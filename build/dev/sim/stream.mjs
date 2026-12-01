// A device on the venue's live stream (Phase 20 Task 61, ADR-709): the
// socket a till holds open, its token in the subprotocol as the till sends
// it (web/shared/realtime.ts), with no topics, so it hears the whole venue,
// while someone is signed in on it: since Task 68 (ADR-725) a till with
// nobody hears no order event, and the soak names Meera on it each time it
// signs her in.
// It notes when each order's first payment is heard, so the soak can time
// how long a till's pay takes to reach another device, day by day. Before
// Task 61 the hub read every order the venue had for each device at each
// event, and no soak saw it: none held a device on the stream.

import { BASE, state, finding } from "./lib.mjs";

const SUBPROTOCOL = "mez.v1"; // hub.Subprotocol
const TOKEN_PREFIX = "token."; // api.tokenProtocolPrefix

// A pay is heard within this, or it is a finding: the hub drains a device
// as soon as an order's events are written.
export const HEARD_WITHIN_MS = 10_000;

// A socket that drops is opened again this many times, the wait doubling
// from REOPEN_WAIT_MS, before the stream is given up for dead.
export const REOPEN_TRIES = 5;
export const REOPEN_WAIT_MS = 250;

// Heard keeps when each order's first payment.tendered was heard, and
// answers whoever waits for one. It is the stream's bookkeeping alone, so
// it is tested without a socket.
export class Heard {
  constructor() { this.at = new Map(); this.waiting = new Map(); this.dead = false; }

  // event takes a message from the stream, heard at a moment
  // (performance.now()). Only an order's first payment counts: a split
  // bill's first pay is the one timed.
  event(msg, at) {
    if (msg?.type !== "event" || msg.event?.type !== "payment.tendered" || this.at.has(msg.order_id)) return;
    this.at.set(msg.order_id, at);
    const done = this.waiting.get(msg.order_id);
    if (done) { this.waiting.delete(msg.order_id); done(at); }
  }

  // when is the moment the order's first payment was heard, waiting up to
  // ms for it; null if it never is, and at once once the stream is dead.
  when(orderId, ms = HEARD_WITHIN_MS) {
    if (this.at.has(orderId)) return Promise.resolve(this.at.get(orderId));
    if (this.dead) return Promise.resolve(null);
    return new Promise((resolve) => {
      const timer = setTimeout(() => { this.waiting.delete(orderId); resolve(null); }, ms);
      this.waiting.set(orderId, (at) => { clearTimeout(timer); resolve(at); });
    });
  }

  // giveUp answers every wait with null, and every later one at once: the
  // stream is gone, and nothing more will be heard on it.
  giveUp() {
    this.dead = true;
    for (const done of this.waiting.values()) done(null);
    this.waiting.clear();
  }

  // forget lets go of what was heard: once a day, the day's orders timed.
  forget() { this.at.clear(); }
}

const wait = (ms) => new Promise((r) => setTimeout(r, ms));

// Stream is one device's socket. open() resolves on the hub's welcome. A
// socket that drops is a finding and is opened again from the last event
// heard, as a till reconnecting asks for what it missed; one that cannot
// be opened again is dead (a finding too), and no pay waits on it.
// createSocket is the WebSocket's maker, a fake one in the tests.
export class Stream {
  constructor(device, { createSocket = (url, protocols) => new WebSocket(url, protocols), tries = REOPEN_TRIES, waitMs = REOPEN_WAIT_MS } = {}) {
    this.device = device;
    this.createSocket = createSocket;
    this.tries = tries;
    this.waitMs = waitMs;
    this.heard = new Heard();
    this.last = 0;
    this.drops = 0;
    this.dead = false;
    this.closing = false;
    this.socket = null;
    this.staff = null; // the session of whoever is signed in on the device
    this.welcomed = false;
    this.answered = null; // resolves a sign-in when the hub has heard it
  }

  // signIn names who is signed in on the device, on the open socket, and
  // resolves when the hub has answered: what is sold after it is heard as
  // it is made. A socket opened later names them in its hello.
  signIn(token) {
    this.staff = token;
    if (!this.socket || !this.welcomed) return Promise.resolve(this);
    return new Promise((resolve) => {
      this.answered = () => resolve(this);
      this.socket.send(JSON.stringify({ type: "session", staff_token: token }));
    });
  }

  open() {
    const token = state.devices?.[this.device]?.token;
    if (!token) return Promise.reject(new Error(`the stream: no token for the device ${this.device}`));
    if (!BASE) return Promise.reject(new Error("the stream: no venue address"));
    const url = BASE.replace(/^http/, "ws") + "/api/v1/stream";
    return new Promise((resolve, reject) => {
      const ws = this.createSocket(url, [SUBPROTOCOL, TOKEN_PREFIX + token]);
      this.socket = ws;
      this.welcomed = false;
      let welcomed = false;
      // No position the first time: from now, as a screen opening fresh.
      // Who the hello named: a sign-in between it and the welcome is said
      // after the welcome.
      let named = null;
      ws.onopen = () => {
        named = this.staff;
        ws.send(JSON.stringify({
          type: "hello",
          ...(this.last > 0 ? { last_event_id: this.last } : {}),
          ...(named ? { staff_token: named } : {}),
        }));
      };
      ws.onmessage = (m) => {
        const at = performance.now();
        let msg;
        try { msg = JSON.parse(m.data); } catch { finding("STREAM-MESSAGE", "P1", `the stream sent what is not JSON: ${String(m.data).slice(0, 120)}`); return; }
        if (msg.type === "welcome") {
          // A later welcome answers a sign-in (or a subscribe).
          if (welcomed) { this.answered?.(); this.answered = null; return; }
          welcomed = true;
          this.welcomed = true;
          if (this.staff && this.staff !== named) ws.send(JSON.stringify({ type: "session", staff_token: this.staff }));
          // Where the hub put it: from now, the first time.
          if (msg.from_event_id > this.last) this.last = msg.from_event_id;
          if (this.closing) ws.close();
          resolve(this);
          return;
        }
        if (msg.type === "error") finding("STREAM-ERROR", "P1", `the stream answered ${msg.code}: ${msg.message}`);
        if ((msg.type === "event" || msg.type === "caught_up") && msg.id > this.last) this.last = msg.id;
        this.heard.event(msg, at);
      };
      ws.onclose = (e) => {
        // A sign-in waiting on this socket is not answered on it: the next
        // one names them in its hello.
        this.welcomed = false;
        this.answered?.();
        this.answered = null;
        if (!welcomed) { reject(new Error(`the stream closed before its welcome: ${e.code} ${e.reason || ""}`)); return; }
        if (this.closing) return;
        this.drops++;
        finding("STREAM-DROPPED", "P1", `the stream to the ${this.device} closed (${e.code} ${e.reason || ""}); opened again from event ${this.last}`);
        this.reopen();
      };
    });
  }

  // reopen opens the socket again, waiting longer between each try; a
  // stream closed meanwhile is left closed, and says nothing.
  async reopen() {
    let failed;
    for (let i = 0; i < this.tries; i++) {
      await wait(this.waitMs * 2 ** i);
      if (this.closing) return;
      try { await this.open(); return; } catch (err) { failed = err; }
    }
    if (this.closing) return;
    this.dead = true;
    this.heard.giveUp();
    finding("STREAM-REOPEN", "P1", `the stream to the ${this.device} could not be opened again in ${this.tries} tries: ${failed?.message}`);
  }

  close() { this.closing = true; this.socket?.close(); }
}
