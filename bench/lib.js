// Shared pieces for the stand-in tests: the browser, the stand-in program, and plain asserts.
let chromium;
try { ({ chromium } = require('playwright')); } catch (e) { ({ chromium } = require(process.env.HUELLA_PLAYWRIGHT || 'playwright-core')); }   // HUELLA_PLAYWRIGHT: where Playwright is, if Node cannot find it by name
const { spawn } = require('child_process');
const fs = require('fs');
const path = require('path');

const sleep = (ms) => new Promise((ok) => setTimeout(ok, ms));
let pass = 0, fail = 0;
const fails = [];
function check(name, cond, extra) {
  if (cond) { pass++; console.log('  ok    ' + name); }
  else { fail++; fails.push(name); console.log('  FAIL  ' + name + (extra !== undefined ? '   -> ' + JSON.stringify(extra) : '')); }
}
function tally() { return { pass, fail, fails }; }

async function browser() {
  return chromium.launch({ executablePath: process.env.HUELLA_CHROME || '/usr/bin/google-chrome', headless: true, args: ['--no-sandbox', '--disable-gpu', '--disable-dev-shm-usage'] });
}

// a picture of a small page, as a browser draws it: something for LINCE to read
async function screenshot(br, html, file, w = 1280, h = 720) {
  const ctx = await br.newContext({ viewport: { width: w, height: h }, deviceScaleFactor: 1 });
  const pg = await ctx.newPage();
  await pg.setContent(html);
  await pg.screenshot({ path: file });
  const boxes = await pg.evaluate(() => Object.fromEntries([...document.querySelectorAll('[id]')].map((e) => { const r = e.getBoundingClientRect(); return [e.id, { x: Math.round(r.left + r.width / 2), y: Math.round(r.top + r.height / 2), x0: Math.round(r.left), y0: Math.round(r.top), x1: Math.round(r.right), y1: Math.round(r.bottom) }]; })));
  await ctx.close();
  return boxes;
}

function startSim(bin, port, png, cwd) {
  const env = Object.assign({}, process.env, { HUELLA_PORT: String(port), HUELLA_NO_BROWSER: '1', HUELLA_SIM: png });
  const p = spawn(bin, [], { cwd, env });
  let log = '';
  p.stdout.on('data', (d) => { log += d; });
  p.stderr.on('data', (d) => { log += d; });
  return { proc: p, log: () => log };
}

function client(port) {
  const base = 'http://127.0.0.1:' + port;
  let token = '';
  return {
    base,
    async up() {
      for (let i = 0; i < 100; i++) {
        try { const t = await (await fetch(base + '/')).text(); const m = t.match(/window\.HUELLA=\{token:"([0-9a-f]+)"/); if (m) { token = m[1]; return; } } catch (e) {}
        await sleep(100);
      }
      throw new Error('the stand-in did not come up');
    },
    async sim(p) { const r = await fetch(base + p); const t = await r.text(); try { return JSON.parse(t); } catch (e) { return t; } },
    async api(p, body) {
      const o = { headers: { 'X-Huella': token } };
      if (body !== undefined) { o.method = 'POST'; o.body = JSON.stringify(body); }
      const r = await fetch(base + p, o); const t = await r.text();
      let j = t; try { j = JSON.parse(t); } catch (e) {}
      return { ok: r.ok, status: r.status, body: j };
    },
    async state() { return (await this.api('/api/state')).body; },
    async macro() { return (await this.api('/api/macro')).body; },
    async until(fn, ms = 8000, every = 40) {
      const end = Date.now() + ms; let s;
      for (;;) { s = await this.state(); let v; try { v = fn(s); } catch (e) { v = false; } if (v) return s; if (Date.now() > end) return null; await sleep(every); }
    },
  };
}

// where the built programs are, and where everything a run makes is put
const WORK = process.env.HUELLA_WORK || path.join(__dirname, 'work');
fs.mkdirSync(path.join(WORK, 'screens'), { recursive: true });

module.exports = { sleep, check, tally, browser, screenshot, startSim, client, fs, path, WORK };
