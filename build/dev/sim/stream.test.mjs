// What the soak's device on the stream keeps (Task 61, ADR-709): when
// each order's first payment was heard, for whoever waits for it.
import { test } from "node:test";
import assert from "node:assert/strict";
import { Heard, Stream } from "./stream.mjs";
import { options, findings, state, setBase } from "./lib.mjs";

const pay = (order) => ({ type: "event", id: 1, order_id: order, event: { type: "payment.tendered" } });

test("a pay heard before it is waited for is answered at once", async () => {
  const h = new Heard();
  h.event(pay("ord_A"), 12.5);
  assert.equal(await h.when("ord_A", 10), 12.5);
});

test("a pay heard while it is waited for answers the wait", async () => {
  const h = new Heard();
  const heard = h.when("ord_A", 1000);
  h.event(pay("ord_A"), 40);
  assert.equal(await heard, 40);
});

test("a split bill's first pay is the one kept", async () => {
  const h = new Heard();
  h.event(pay("ord_A"), 1);
  h.event(pay("ord_A"), 2);
  assert.equal(await h.when("ord_A", 10), 1);
});

test("only a payment counts, and only an event", async () => {
  const h = new Heard();
  h.event({ type: "event", id: 2, order_id: "ord_A", event: { type: "order.closed" } }, 1);
  h.event({ type: "caught_up", id: 3 }, 2);
  h.event(undefined, 3);
  assert.equal(await h.when("ord_A", 5), null);
});

test("a pay never heard is null, and its wait let go", async () => {
  const h = new Heard();
  assert.equal(await h.when("ord_B", 5), null);
  assert.equal(h.waiting.size, 0);
});

test("forgetting lets go of what was heard", async () => {
  const h = new Heard();
  h.event(pay("ord_A"), 1);
  h.forget();
  assert.equal(await h.when("ord_A", 5), null);
});

test("a stream given up answers every wait with null, at once after", async () => {
  const h = new Heard();
  const waiting = h.when("ord_A", 60_000);
  h.giveUp();
  assert.equal(await waiting, null);
  assert.equal(await h.when("ord_B", 60_000), null);
  assert.equal(h.waiting.size, 0);
});

// A WebSocket that does what a test tells it: opened at once, a message
// or a close when the test sends one.
function fakes() {
  const sockets = [];
  class Fake {
    constructor(url, protocols) { this.url = url; this.protocols = protocols; this.sent = []; sockets.push(this); queueMicrotask(() => this.onopen?.()); }
    send(s) { this.sent.push(JSON.parse(s)); }
    close() { this.closed = true; queueMicrotask(() => this.onclose?.({ code: 1000, reason: "" })); }
    say(msg) { this.onmessage({ data: typeof msg === "string" ? msg : JSON.stringify(msg) }); }
    drop() { this.onclose({ code: 1006, reason: "" }); }
  }
  return { sockets, createSocket: (url, protocols) => new Fake(url, protocols) };
}
const settle = () => new Promise((r) => setTimeout(r, 20));
const welcome = (from) => ({ type: "welcome", from_event_id: from, latest_event_id: from });

function onAVenue() {
  options.echo = false;
  setBase("http://127.0.0.1:9");
  state.devices = { till: { token: "nfd_abc" } };
}

test("the stream says hello as the till does, hears from where the hub puts it, and keeps its place", async () => {
  onAVenue();
  const { sockets, createSocket } = fakes();
  const s = new Stream("till", { createSocket });
  const opening = s.open();
  await settle();
  assert.equal(sockets[0].url, "ws://127.0.0.1:9/api/v1/stream");
  assert.deepEqual(sockets[0].protocols, ["mez.v1", "token.nfd_abc"]);
  assert.deepEqual(sockets[0].sent, [{ type: "hello" }]);
  sockets[0].say(welcome(40));
  assert.equal(await opening, s);
  assert.equal(s.last, 40);
  sockets[0].say({ type: "event", id: 41, order_id: "ord_A", event: { type: "payment.tendered" } });
  sockets[0].say({ type: "caught_up", id: 43 });
  assert.equal(s.last, 43);
  assert.equal(typeof (await s.heard.when("ord_A", 10)), "number");
  const before = findings.length;
  sockets[0].say("not json");
  assert.equal(findings.at(-1).id, "STREAM-MESSAGE");
  s.close();
  await settle();
  assert.equal(findings.length, before + 1, "a stream closed by the soak says nothing more");
});

test("a dropped stream is a finding, and is opened again from the last event heard", async () => {
  onAVenue();
  const { sockets, createSocket } = fakes();
  const s = new Stream("till", { createSocket, waitMs: 1 });
  const opening = s.open();
  await settle();
  sockets[0].say(welcome(40));
  await opening;
  sockets[0].say({ type: "caught_up", id: 45 });
  const before = findings.length;
  sockets[0].drop();
  assert.equal(findings.at(-1).id, "STREAM-DROPPED");
  await settle();
  assert.equal(sockets.length, 2);
  assert.deepEqual(sockets[1].sent, [{ type: "hello", last_event_id: 45 }]);
  sockets[1].say(welcome(45));
  await settle();
  assert.equal(s.drops, 1);
  assert.equal(s.dead, false);
  assert.equal(findings.length, before + 1);
  s.close();
  await settle();
});

test("a stream that cannot be opened again is dead, said once, and no pay waits on it", async () => {
  onAVenue();
  const { sockets, createSocket } = fakes();
  const s = new Stream("till", { createSocket, tries: 3, waitMs: 1 });
  const opening = s.open();
  await settle();
  sockets[0].say(welcome(40));
  await opening;
  const waiting = s.heard.when("ord_A", 60_000);
  const before = findings.length;
  sockets[0].drop();
  for (let i = 1; i <= 3; i++) {
    while (sockets.length <= i) await settle();
    sockets[i].drop(); // closed before its welcome: refused
  }
  assert.equal(await waiting, null);
  await settle();
  assert.equal(s.dead, true);
  assert.deepEqual(findings.slice(before).map((f) => f.id), ["STREAM-DROPPED", "STREAM-REOPEN"]);
});

test("a stream closed while it is being opened again says nothing", async () => {
  onAVenue();
  const { sockets, createSocket } = fakes();
  const s = new Stream("till", { createSocket, waitMs: 1 });
  const opening = s.open();
  await settle();
  sockets[0].say(welcome(40));
  await opening;
  sockets[0].drop();
  const before = findings.length;
  while (sockets.length < 2) await settle();
  s.close(); // mid-handshake: its welcome has not come
  await settle();
  assert.equal(s.dead, false);
  assert.equal(findings.length, before);
});

test("the stream names who is signed in on the till: in the hello, and on the socket as it changes (ADR-725)", async () => {
  onAVenue();
  const { sockets, createSocket } = fakes();
  const s = new Stream("till", { createSocket });
  const opening = s.open();
  await settle();
  assert.deepEqual(sockets[0].sent, [{ type: "hello" }], "nobody signed in yet: the hello names nobody");
  sockets[0].say(welcome(40));
  await opening;

  const signing = s.signIn("nfs_meera");
  assert.deepEqual(sockets[0].sent.at(-1), { type: "session", staff_token: "nfs_meera" });
  let answered = false;
  signing.then(() => { answered = true; });
  await settle();
  assert.equal(answered, false, "a sign-in is not done until the hub answers it");
  sockets[0].say(welcome(40));
  assert.equal(await signing, s);

  // A socket opened again names her in its hello.
  sockets[0].drop();
  await new Promise((r) => setTimeout(r, 300));
  assert.equal(sockets.length, 2);
  assert.deepEqual(sockets[1].sent, [{ type: "hello", last_event_id: 40, staff_token: "nfs_meera" }]);
  sockets[1].say(welcome(40));
  s.close();
  await settle();
});

test("a sign-in waiting on a socket that drops is let go, not left hanging", async () => {
  onAVenue();
  const { sockets, createSocket } = fakes();
  const s = new Stream("till", { createSocket, waitMs: 1 });
  const opening = s.open();
  await settle();
  sockets[0].say(welcome(1));
  await opening;
  const signing = s.signIn("nfs_meera");
  sockets[0].drop();
  assert.equal(await signing, s);
  s.close();
  await settle();
});
