// Stand-in ESC/POS printers. Each listens on its own address, keeps every job
// as raw bytes and as decoded text, and appends a line to an index, so the
// simulation reads the paper the venue printed.
//
//   node printers.mjs <out-dir> receipt=127.0.0.1 kitchen=127.0.0.2 bar=127.0.0.3
//
// mez takes a printer on this computer at port 9100 only, so each stand-in
// has a loopback address of its own (Windows and Linux answer all of
// 127.0.0.0/8; macOS needs an alias for each). host:port is taken too.
// `touch <out-dir>/<name>.down` switches that printer off (its port closed,
// so a job is refused, as with a printer that has no power); remove the file
// to switch it on. A stand-in that accepted and dropped the bytes would be
// marked done by mez: raw 9100 has no answer.
import net from "node:net";
import fs from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

// decode reads the printable text of an ESC/POS stream, and notes the commands
// that matter to a reader: cut, drawer kick, QR and barcode payloads, images.
export function decode(buf) {
  let out = "";
  const notes = [];
  let i = 0;
  const n = buf.length;
  while (i < n) {
    const b = buf[i];
    if (b === 0x1b) {
      const c = buf[i + 1];
      if (c === 0x40) { i += 2; continue; } // init
      if (c === 0x70) { notes.push("DRAWER_KICK"); out += "[[DRAWER KICK]]\n"; i += 5; continue; } // ESC p
      if (c === 0x61 || c === 0x45 || c === 0x21 || c === 0x52 || c === 0x4d || c === 0x2d || c === 0x4a) { i += 3; continue; } // align, bold, mode, charset, font, underline, feed dots
      if (c === 0x64) { out += "\n".repeat(buf[i + 2] || 0); i += 3; continue; } // feed n lines
      if (c === 0x74) { notes.push("CODEPAGE_" + buf[i + 2]); i += 3; continue; }
      if (c === 0x33) { i += 3; continue; } // line spacing n
      if (c === 0x32) { i += 2; continue; } // default line spacing
      if (c === 0x2a) { // bit image
        const m = buf[i + 2], cols = buf[i + 3] + buf[i + 4] * 256;
        notes.push("BITIMAGE"); i += 5 + (m === 32 || m === 33 ? cols * 3 : cols); continue;
      }
      i += 2; continue;
    }
    if (b === 0x1d) {
      const c = buf[i + 1];
      if (c === 0x56) { // cut
        notes.push("CUT"); out += "[[CUT]]\n";
        const m = buf[i + 2];
        i += m === 65 || m === 66 ? 4 : 3; continue;
      }
      if (c === 0x21 || c === 0x42 || c === 0x48 || c === 0x68 || c === 0x77 || c === 0x66) { i += 3; continue; } // size, reverse, barcode params
      if (c === 0x6b) { // barcode
        const m = buf[i + 2];
        if (m >= 65) {
          const len = buf[i + 3];
          let data = buf.subarray(i + 4, i + 4 + len).toString("latin1");
          if (m === 73) data = data.replace(/^\{[ABC]/, ""); // CODE128 names its code set first, as mez sends "{B"
          out += `[[BARCODE ${data}]]\n`; notes.push("BARCODE"); i += 4 + len; continue;
        }
        let j = i + 3; while (j < n && buf[j] !== 0) j++;
        out += `[[BARCODE ${buf.subarray(i + 3, j).toString("latin1")}]]\n`; notes.push("BARCODE"); i = j + 1; continue;
      }
      if (c === 0x28 && buf[i + 2] === 0x6b) { // QR family: GS ( k pL pH cn fn ...
        const len = buf[i + 3] + buf[i + 4] * 256;
        if (buf[i + 5] === 49 && buf[i + 6] === 80) { out += `[[QR ${buf.subarray(i + 8, i + 5 + len).toString("utf8")}]]\n`; notes.push("QR"); }
        i += 5 + len; continue;
      }
      if (c === 0x76 && buf[i + 2] === 0x30) { // raster image GS v 0
        const w = buf[i + 4] + buf[i + 5] * 256, h = buf[i + 6] + buf[i + 7] * 256;
        out += `[[IMAGE ${w * 8}x${h}]]\n`; notes.push("IMAGE"); i += 8 + w * h; continue;
      }
      if (c === 0x4c || c === 0x57) { i += 4; continue; }
      i += 3; continue;
    }
    // DLE DC4 1 m t is how mez kicks the drawer (escpos.KickDrawer); any
    // other DLE is a status request of three bytes.
    if (b === 0x10) {
      if (buf[i + 1] === 0x14 && buf[i + 2] === 0x01) { notes.push("DRAWER_KICK"); out += "[[DRAWER KICK]]\n"; i += 5; continue; }
      i += 3; continue;
    }
    if (b === 0x0a) { out += "\n"; i++; continue; }
    if (b < 0x20) { i++; continue; }
    // a run of text, read as UTF-8 if it is UTF-8, else as latin1
    let j = i; while (j < n && buf[j] >= 0x20 && buf[j] !== 0x1b && buf[j] !== 0x1d) j++;
    const run = buf.subarray(i, j);
    const utf = run.toString("utf8");
    out += utf.includes("�") ? run.toString("latin1") : utf;
    i = j;
  }
  return { text: out, notes };
}

// parseSpec reads "name=host[:port]"; a host on its own is port 9100.
export function parseSpec(spec) {
  const m = /^([a-z][a-z0-9-]*)=([^:]+)(?::(\d+))?$/i.exec(spec);
  if (!m) throw new Error(`a printer is name=host or name=host:port, such as receipt=127.0.0.1, not ${spec}`);
  return { name: m[1], host: m[2], port: Number(m[3] || 9100) };
}

// startPrinters starts one stand-in per spec ({name, host, port}) writing
// under outDir. It resolves once each is listening (or switched off), and
// rejects if an address cannot be had. stop() closes them all.
export async function startPrinters(outDir, specs, { log = () => {} } = {}) {
  fs.mkdirSync(outDir, { recursive: true });
  let seq = 0;
  for (const f of fs.readdirSync(outDir, { recursive: true })) {
    const m = /(\d{4,})\.txt$/.exec(String(f));
    if (m) seq = Math.max(seq, Number(m[1]));
  }
  const timers = [];
  const servers = new Map(); // name -> server, or null while one is starting
  const sockets = new Set();
  let stopped = false;
  const close = (s) => new Promise((r) => s.close(() => r()));
  const listen = (p) => new Promise((resolve, reject) => {
    const dir = path.join(outDir, p.name);
    fs.mkdirSync(dir, { recursive: true });
    const server = net.createServer((sock) => {
      sockets.add(sock);
      const chunks = [];
      sock.on("data", (d) => chunks.push(d));
      sock.on("error", () => {});
      sock.on("close", () => {
        sockets.delete(sock);
        const buf = Buffer.concat(chunks);
        if (buf.length === 0) return;
        const id = String(++seq).padStart(4, "0");
        const { text, notes } = decode(buf);
        try {
          fs.mkdirSync(dir, { recursive: true });
          fs.writeFileSync(path.join(dir, `${id}.bin`), buf);
          fs.writeFileSync(path.join(dir, `${id}.txt`), text);
          const first = text.split("\n").map((s) => s.trim()).filter(Boolean).slice(0, 3).join(" | ");
          fs.appendFileSync(path.join(outDir, "index.log"), `${new Date().toISOString()} ${p.name} ${id} ${buf.length}B [${notes.join(",")}] ${first}\n`);
        } catch (e) {
          log(`printer ${p.name}: job ${id} not kept: ${e.message}`);
        }
      });
    });
    server.once("error", (e) => reject(new Error(`printer ${p.name} on ${p.host}:${p.port}: ${e.message}`)));
    server.listen(p.port, p.host, () => {
      server.removeAllListeners("error");
      server.on("error", (e) => log(`printer ${p.name}: ${e.message}`));
      log(`printer ${p.name} on ${p.host}:${p.port}`);
      resolve(server);
    });
  });
  const stop = async () => {
    stopped = true;
    for (const t of timers) clearInterval(t);
    for (const s of sockets) s.destroy();
    await Promise.all([...servers.values()].filter(Boolean).map(close));
    servers.clear();
  };
  const down = (p) => fs.existsSync(path.join(outDir, p.name + ".down"));
  try {
    for (const p of specs) {
      if (!down(p)) servers.set(p.name, await listen(p));
      // Switched off and on by its .down file, looked at five times a second.
      timers.push(setInterval(() => {
        if (stopped) return;
        const s = servers.get(p.name);
        if (down(p) && s) { s.close(); servers.delete(p.name); log(`printer ${p.name} off`); }
        if (!down(p) && !servers.has(p.name)) {
          servers.set(p.name, null);
          listen(p).then(
            (srv) => (stopped ? close(srv) : servers.set(p.name, srv)),
            (e) => { servers.delete(p.name); log(e.message); },
          );
        }
      }, 200));
    }
  } catch (e) {
    await stop(); // the ones already listening, and their timers
    throw e;
  }
  return { specs, stop };
}

// Run by hand: node printers.mjs <out-dir> name=host[:port] ...
if (import.meta.url === pathToFileURL(process.argv[1] || "").href) {
  const [outDir, ...args] = process.argv.slice(2);
  if (!outDir || !args.length) {
    console.error("usage: node printers.mjs <out-dir> receipt=127.0.0.1 kitchen=127.0.0.2 bar=127.0.0.3");
    process.exit(2);
  }
  await startPrinters(outDir, args.map(parseSpec), { log: console.log });
}
