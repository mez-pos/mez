// The kills' own checks, checked: the gate the sellers wait at, a request
// sent again with its own key until it is answered, what the database must
// hold of what the sellers were told, and the paper read for a job printed
// again with no REPEAT on it. `make test` runs these; the kills themselves
// need the sim build (make sim-kills).
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { options } from "./lib.mjs";
import { Gate, call, lost, paper, repeats, readPrinter, printedSoFar } from "./kills.mjs";

options.echo = false;

test("the gate lets everyone through while open, and no one while shut until it opens", async () => {
  const g = new Gate();
  await g.pass();
  g.shut();
  let through = 0;
  const waiting = [g.pass().then(() => through++), g.pass().then(() => through++)];
  await new Promise((r) => setTimeout(r, 20));
  assert.equal(through, 0);
  g.release();
  await Promise.all(waiting);
  assert.equal(through, 2);
  await g.pass();
});

test("a gate ended turns away everyone waiting and everyone after, with why: a run that cannot go on stops", async () => {
  const g = new Gate(), why = new Error("the server did not start again");
  g.shut();
  const waiting = g.pass();
  g.end(why);
  await assert.rejects(waiting, /did not start again/);
  await assert.rejects(g.pass(), /did not start again/);
  const stats = { unanswered: 0, answeredAgain: 0, errors: [] };
  await assert.rejects(call(flaky(0), "POST", "/api/v1/orders", {}, { gate: g, stats }), /did not start again/, "a request is never sent past an ended gate");
});

// A device that gives no answer to the first `drops` requests.
const flaky = (drops, answer = { status: 200, json: {} }) => {
  const keys = [];
  return { keys, req: async (method, p, body, { key }) => { keys.push(key); if (keys.length <= drops) throw new Error("fetch failed"); return answer; } };
};

test("a request with no answer is sent again with the same key, and its answer is the one returned", async () => {
  const a = flaky(2), stats = { unanswered: 0, answeredAgain: 0, errors: [] };
  const r = await call(a, "POST", "/api/v1/orders/ord_1/payments", { method: "cash" }, { gate: new Gate(), stats });
  assert.equal(r.status, 200);
  assert.equal(a.keys.length, 3);
  assert.equal(new Set(a.keys).size, 1, "one key for every try");
  assert.deepEqual(stats, { unanswered: 2, answeredAgain: 1, errors: [] });
});

test("each request has a key of its own, and an answer of 500 or more is kept", async () => {
  const a = flaky(0, { status: 503, code: "unavailable", json: {} }), stats = { unanswered: 0, answeredAgain: 0, errors: [] };
  const g = new Gate();
  await call(a, "POST", "/api/v1/orders/ord_9x/send", undefined, { gate: g, stats });
  await call(a, "POST", "/api/v1/orders/ord_9x/send", undefined, { gate: g, stats });
  assert.notEqual(a.keys[0], a.keys[1]);
  assert.deepEqual(stats.errors, ["POST /api/v1/orders/ord/send 503 unavailable", "POST /api/v1/orders/ord/send 503 unavailable"]);
});

test("a request never answered is given up on, with what it was", async () => {
  const stats = { unanswered: 0, answeredAgain: 0, errors: [] };
  await assert.rejects(call(flaky(10), "POST", "/api/v1/orders", {}, { gate: new Gate(), stats, triesMax: 1 }), /POST \/api\/v1\/orders: no answer after 2 tries \(fetch failed\)/);
});

test("a request waits at a shut gate, and goes once it opens", async () => {
  const g = new Gate(), a = flaky(0), stats = { unanswered: 0, answeredAgain: 0, errors: [] };
  g.shut();
  const p = call(a, "GET", "/api/v1/floor/live", undefined, { gate: g, stats });
  await new Promise((r) => setTimeout(r, 20));
  assert.equal(a.keys.length, 0, "nothing sent while the gate is shut");
  g.release();
  await p;
  assert.equal(a.keys.length, 1);
});

test("what the sellers were told is held to the database: an order, an invoice, the invoice's order", () => {
  const told = { orders: new Set(["ord_a", "ord_b"]), invoices: new Map([["SLC/26-27/000001", "ord_a"], ["SLC/26-27/000002", "ord_b"]]) };
  const rows = { orders: [{ ord: "ord_a" }, { ord: "ord_b" }, { ord: "ord_c" }], invoices: [{ no: "SLC/26-27/000001", ord: "ord_a" }, { no: "SLC/26-27/000002", ord: "ord_b" }] };
  assert.deepEqual(lost(told, rows), [], "an order the sellers were not told of is no loss");
  assert.deepEqual(lost(told, { ...rows, orders: [{ ord: "ord_a" }] }), ["order ord_b, which a seller was told was opened, is not there"]);
  assert.deepEqual(lost(told, { ...rows, invoices: rows.invoices.slice(0, 1) }), ["invoice SLC/26-27/000002 on ord_b, which a seller was told was issued, is not there"]);
  assert.deepEqual(lost(told, { ...rows, invoices: [rows.invoices[0], { no: "SLC/26-27/000002", ord: "ord_a" }] }), ["invoice SLC/26-27/000002 is on ord_a, where a seller was told it was issued on ord_b"]);
});

const receipt = (no) => `SAFFRON LANE CAFE\nTAX INVOICE\nSLC/26-27/${no}\nMasala Chai   1   40.00\nTOTAL 42.00\n[[CUT]]\n`;
const repeat = (text, kitchen = false) => `REPEAT\nMAY HAVE PRINTED ALREADY\n${kitchen ? "MAKE IT ONCE\n" : ""}${text}`;
const copies = (...texts) => texts.map((text, i) => ({ n: i + 1, text }));

test("a copy is read without its banner or its late line, and a drawer's kick alone holds nothing", () => {
  const kot = "KITCHEN\nT1 #12\nLATE: SENT 15:15, PRINTED 15:21\nMasala Dosa x1\n";
  assert.deepEqual(paper(repeat(kot, true)), { body: "KITCHEN\nT1 #12\nMasala Dosa x1", marked: true, content: true });
  assert.deepEqual(paper(kot), { body: "KITCHEN\nT1 #12\nMasala Dosa x1", marked: false, content: true });
  assert.equal(paper("[[DRAWER KICK]]\n").content, false);
  assert.equal(paper("SAFFRON\r\nREPEAT\r\n").marked, true, "read from a file with Windows line ends");
  const wrapped = "KITCHEN\nT1 #12\nLATE: SENT 22 NOV 23:50,\nPRINTED 00:10\nMasala Dosa x1\n";
  assert.equal(paper(wrapped).body, "KITCHEN\nT1 #12\nMasala Dosa x1", "a late line wrapped on a narrow roll goes whole");
  assert.equal(paper("KITCHEN\nLATE: SENT 15:15, PRINTED 15:21\nPRINTED 15:21\n").body, "KITCHEN\nPRINTED 15:21", "only a late line's own second line goes with it");
});

test("jobs printed once each are not repeats", () => {
  assert.deepEqual(repeats(copies(receipt("000001"), receipt("000002"))), { copies: 2, jobs: 2, twice: 0, marked: 0, cut: 0, unplaced: 0, unmarked: [] });
});

test("a job printed again headed REPEAT is a repeat said; one printed again bare is not", () => {
  const said = repeats(copies(receipt("000001"), repeat(receipt("000001"))));
  assert.equal(said.twice, 1); assert.equal(said.marked, 1); assert.deepEqual(said.unmarked, []);
  const bare = repeats(copies(receipt("000001"), receipt("000002"), receipt("000001")));
  assert.equal(bare.twice, 1);
  assert.deepEqual(bare.unmarked, [{ first: "SAFFRON LANE CAFE", copies: [1, 3], unmarked: [3] }]);
  const kicked = repeats(copies(`[[DRAWER KICK]]\n${receipt("000004")}`, `[[DRAWER KICK]]\n${receipt("000004")}`));
  assert.equal(kicked.unmarked[0].first, "SAFFRON LANE CAFE", "a cash receipt is named by its print, not by the drawer's kick before it");
});

test("a job whose only copy is headed REPEAT is no repeat: nothing went before it", () => {
  const r = repeats(copies(repeat(receipt("000001"))));
  assert.equal(r.twice, 0); assert.equal(r.marked, 1); assert.deepEqual(r.unmarked, []);
});

test("a copy cut short goes with its job, whose next copy must say REPEAT", () => {
  const full = receipt("000007"), cut = full.slice(0, full.indexOf("Masala") + 8);
  const said = repeats(copies(receipt("000006"), cut, repeat(full)));
  assert.equal(said.jobs, 2); assert.equal(said.cut, 1); assert.equal(said.twice, 1); assert.deepEqual(said.unmarked, []);
  const bare = repeats(copies(cut, full));
  assert.deepEqual(bare.unmarked.map((u) => u.unmarked), [[2]]);
  // cut twice: the first send, then the send again, headed REPEAT, cut too
  const chain = repeats(copies(full.slice(0, 30), repeat(full).slice(0, 70), repeat(full)));
  assert.equal(chain.jobs, 1, "cuts of one job of two lengths go with it"); assert.equal(chain.cut, 2); assert.deepEqual(chain.unmarked, []);
  const bareChain = repeats(copies(full.slice(0, 30), full.slice(0, 50), repeat(full)));
  assert.deepEqual(bareChain.unmarked.map((u) => u.unmarked), [[2]], "a second cut copy with no REPEAT on it");
});

test("a copy cut so short it could be the start of any of several jobs is counted, and put with none", () => {
  const r = repeats(copies("SAFFRON LANE CAFE\nTAX", receipt("000001"), receipt("000002")));
  assert.equal(r.unplaced, 1); assert.equal(r.jobs, 2); assert.equal(r.twice, 0);
});

test("drawer kicks, every one alike, are not jobs printed twice", () => {
  const r = repeats(copies("[[DRAWER KICK]]\n", "[[DRAWER KICK]]\n", receipt("000001")));
  assert.equal(r.copies, 1); assert.equal(r.twice, 0);
});

test("a printer's copies are read in the order it printed them, its own files and no others", () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "mez-kills-test-"));
  try {
    fs.writeFileSync(path.join(dir, "0010.txt"), "ten");
    fs.writeFileSync(path.join(dir, "0002.txt"), "two");
    fs.writeFileSync(path.join(dir, "0002.bin"), "bytes");
    fs.writeFileSync(path.join(dir, "notes.txt"), "not a copy");
    assert.deepEqual(readPrinter(dir), [{ n: 2, text: "two" }, { n: 10, text: "ten" }]);
  } finally { fs.rmSync(dir, { recursive: true, force: true }); }
});

test("what the printers had kept before the kills is the highest copy of any of them, in their one series", () => {
  const prints = fs.mkdtempSync(path.join(os.tmpdir(), "mez-kills-test-"));
  try {
    assert.equal(printedSoFar(path.join(prints, "none")), 0, "no printers yet");
    for (const [p, n] of [["receipt", "0003"], ["kitchen", "0007"], ["bar", "0005"]]) { fs.mkdirSync(path.join(prints, p)); fs.writeFileSync(path.join(prints, p, `${n}.txt`), "x"); }
    fs.writeFileSync(path.join(prints, "index.log"), "a line per job");
    assert.equal(printedSoFar(prints), 7);
  } finally { fs.rmSync(prints, { recursive: true, force: true }); }
});
