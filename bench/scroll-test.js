// HUELLA r30 on the stand-in screen: how far the page goes. A page that the wheel scrolls stands behind a window of the
// stand-in screen (see /sim/page in plat_sim.go); the real page of the program runs in a real browser beside it.
// What is under test: a recorded turn keeps the distance the page went, measured off the camera's frames, and a run
// turns the wheel until the page has gone as far again - whatever a notch is worth by then, and whether or not the page
// is ready for it.   Run through run.sh:  ./run.sh <the source> sim
const L = require('./lib.js');
const { sleep, check } = L;
const enc = encodeURIComponent;
const VK = { L: 1, M: 4, F5: 116, CTRL: 162 };
const WIN = { x: 320, y: 80, w: 900, h: 620 };   // the window the page is seen through
const AT = { x: 760, y: 400 };                   // where the wheel is turned: over the page
const OFF = { x: 150, y: 400 };                  // and a point beside it, where nothing scrolls

const words = 'inverter relay breaker feeder busbar transformer switchgear controller battery string combiner tracker module rectifier contactor fuse disconnect meter recloser capacitor reactor'.split(' ');
function rnd(seed) { let s = seed >>> 0; return () => (s = (s * 1664525 + 1013904223) >>> 0) / 4294967296; }
function para(r, n) { const t = []; for (let i = 0; i < n; i++) t.push(words[Math.floor(r() * words.length)]); const s = t.join(' '); return s[0].toUpperCase() + s.slice(1) + '.'; }
const frameHtml = `<!doctype html><meta charset="utf-8"><body style="margin:0;background:#fff;color:#1a1a1a;font:16px/1.4 Arial,Helvetica,sans-serif">
 <div style="height:56px;background:#f0f0f0;border-bottom:1px solid #ccc;font-weight:700;font-size:18px;padding:16px 24px;box-sizing:border-box">Feed</div>
 <div style="position:absolute;left:24px;top:96px;width:250px;line-height:2.2"><b>Popular</b><br>Saved posts<br>History<br>Settings<br>Help and support</div></body>`;
function tallHtml(seed) {
  const r = rnd(seed); let h = '';
  for (let i = 0; i < 44; i++) {
    const hue = Math.floor(r() * 360);
    h += `<div class="post"><h3>${para(r, 4 + Math.floor(r() * 4))}</h3><p>${para(r, 18 + Math.floor(r() * 40))}</p>` +
      (r() < 0.35 ? `<div style="height:${60 + Math.floor(r() * 120)}px;border-radius:6px;background:linear-gradient(${Math.floor(r() * 180)}deg,hsl(${hue} 70% 55%),hsl(${(hue + 90) % 360} 60% 35%))"></div>` : '') +
      `<a id="l${i}" href="#">Open thread ${100 + i * 7}</a></div>`;
  }
  return `<!doctype html><meta charset="utf-8"><style>body{margin:0;background:#fff;color:#1a1a1a;font:16px/1.45 Arial,Helvetica,sans-serif}
   .post{padding:14px 22px;border-bottom:1px solid #d0d0d0}h3{margin:0 0 6px;font-size:19px}p{margin:0 0 8px}a{color:#1d4ed8;font-weight:700;font-size:17px;text-decoration:none}</style>${h}`;
}

// a feed, as a site would lay one out: the page itself scrolls
function feedHtml(seed) {
  const r = rnd(seed); let h = '';
  for (let i = 0; i < 50; i++) {
    const hue = Math.floor(r() * 360), kind = r();
    h += `<div class="card"><div class="t">${para(r, 5 + Math.floor(r() * 6))}</div><div class="m">r/${words[Math.floor(r() * words.length)]} · ${1 + Math.floor(r() * 23)} hr. ago</div>` +
      (i === 2 ? '<div class="film"></div>' : kind < 0.35 ? `<div class="pic" style="height:${120 + Math.floor(r() * 200)}px;background:linear-gradient(${Math.floor(r() * 180)}deg,hsl(${hue} 70% 55%),hsl(${(hue + 80) % 360} 60% 35%))"></div>` : `<p>${para(r, 20 + Math.floor(r() * 40))}</p>`) +
      `<div class="b"><span>▲ ${Math.floor(r() * 900)}</span><span>${Math.floor(r() * 400)} comments</span><span>Share</span></div></div>`;
  }
  return `<!doctype html><meta charset="utf-8"><style>
  body{margin:0;background:#f2f4f5;font:15px/1.45 Arial,Helvetica,sans-serif;color:#1a1a1b}
  .top{position:sticky;top:0;height:52px;background:#fff;border-bottom:1px solid #ccc;display:flex;align-items:center;padding:0 20px;font-weight:700;z-index:2}
  .col{width:620px;margin:14px 0 0 250px}.card{background:#fff;border:1px solid #d7d9db;border-radius:8px;padding:12px 16px;margin-bottom:12px}
  .card:hover{background:#f6f8fa;border-color:#8a8d91}.t{font-size:18px;font-weight:600}.m{font-size:12px;color:#666;margin:2px 0 8px}
  .pic{border-radius:6px}.b{display:flex;gap:18px;font-size:13px;color:#444;margin-top:8px}
  .film{height:230px;border-radius:6px;background:repeating-linear-gradient(45deg,#222 0 12px,#e8e8e8 12px 24px);background-size:34px 34px;animation:f .6s linear infinite}@keyframes f{to{background-position:34px 0}}
  .side{position:fixed;left:910px;top:80px;width:300px;background:#fff;border:1px solid #d7d9db;border-radius:8px;padding:12px}
  </style><div class="top">feed</div><div class="side"><b>Popular communities</b><p>${para(r, 40)}</p></div><div class="col">${h}</div>`;
}

(async () => {
  const br = await L.browser();
  const dir = L.path.join(L.WORK, 'screens');
  const png = (k) => L.path.join(dir, k + '.png');
  await L.screenshot(br, frameHtml, png('frame'), 1280, 720);
  const tall = {};
  for (const [k, seed] of [['tall', 5], ['other', 99]]) {       // the page, and a different page of the same make
    const ctx = await br.newContext({ viewport: { width: WIN.w, height: 700 }, deviceScaleFactor: 1 });
    const pg = await ctx.newPage();
    await pg.setContent(tallHtml(seed));
    await pg.screenshot({ path: png(k), fullPage: true });
    tall[k] = await pg.evaluate(() => ({ h: document.documentElement.scrollHeight, links: [...document.querySelectorAll('a[id]')].map((e) => { const b = e.getBoundingClientRect(); return { id: e.id, text: e.textContent, x: Math.round(b.left + b.width / 2), y: Math.round(b.top + b.height / 2) }; }) }));
    await ctx.close();
  }
  const blank = png('blankpage');                                 // a page with nothing on it to go by
  { const ctx = await br.newContext({ viewport: { width: WIN.w, height: 700 } }); const pg = await ctx.newPage(); await pg.setContent('<body style="margin:0;background:#fff;height:4000px"></body>'); await pg.screenshot({ path: blank, fullPage: true }); await ctx.close(); }

  // a macro as r10 wrote them: one turn of the wheel, with no distance to it
  const macroFile = L.path.join(L.WORK, 'huella-macro.json');
  L.fs.writeFileSync(macroFile, JSON.stringify({ tool: 'HUELLA', rev: 'r10', note: '', steps: [{ id: 1, gap: 0, x: AT.x, y: AT.y, screen: [1280, 720], win: 'Feed - Test Browser', wheel: { dy: -360, n: 3, ms: 40 }, read: true }] }));

  const port = 9393, sim = L.startSim(L.path.join(L.WORK, 'huella-sim'), port, png('frame'), L.WORK);
  const c = L.client(port);
  const pageErrors = [];
  let ctx;
  try {
    await c.up();
    ctx = await br.newContext({ viewport: { width: 1300, height: 900 } });
    const pg = await ctx.newPage();
    pg.on('pageerror', (e) => pageErrors.push(e.message));
    pg.on('console', (m) => { if (m.type() === 'error' && !/Failed to load resource/.test(m.text())) pageErrors.push('console: ' + m.text()); });
    await pg.goto(c.base + '/');
    await sleep(800);
    await c.sim('/sim/title?t=' + enc('Feed - Test Browser'));

    const down = (x, y, vk = VK.L, ms = 60) => c.sim(`/sim/down?x=${x}&y=${y}&vk=${vk}&ms=${ms}`);
    const key = async (vk, ms = 60) => { const r = await c.sim(`/sim/down?vk=${vk}&ms=${ms}`); if (vk >= 112 && vk <= 122 || vk === 27) await sleep(ms + 80); return r; };
    const wheel = (x, y, o) => c.sim(`/sim/wheel?x=${x}&y=${y}&dy=${o.dy || 0}&dx=${o.dx || 0}&n=${o.n || 1}&ms=${o.ms || 0}`);
    const page = (q = '') => c.sim('/sim/page' + (q ? '?' + q : ''));
    const put = (k, q = '') => page(`png=${enc(k === 'blank' ? blank : png(k))}&x=${WIN.x}&y=${WIN.y}&w=${WIN.w}&h=${WIN.h}` + (q ? '&' + q : ''));
    const rest = async () => { let a = -1; for (let i = 0; i < 80; i++) { const p = await page(); if (p.off === p.to && p.off === a) return p.off; a = p.off; await sleep(120); } return a; };
    const rec = async (delay = 0) => { await c.api('/api/clear', null); await c.until((s) => s.steps.length === 0); await c.api('/api/rec?on=1&delay=' + delay, null); const s = await c.until((s) => s.mode === 'rec' && s.arm === 0 && s.wheel.on, 9000); await sleep(350); return s; };
    const endRec = async () => { await key(VK.F5); return c.until((s) => s.mode === 'idle'); };
    const measured = (i, ms = 4000) => c.until((s) => s.steps[i] && s.steps[i].wheel && typeof s.steps[i].wheel.px === 'number', ms);
    const allRead = (n) => c.until((s) => s.steps.length === n && s.steps.every((x) => x.keys || (x.read && (!x.to || x.to.read))), 20000);
    const play = (delay = 0) => c.api('/api/play?on=1&delay=' + delay, null);
    const ended = (ms = 40000) => c.until((s) => s.mode === 'idle' && s.last && (s.last.state === 'done' || s.last.state === 'stopped'), ms);
    const hands = async (clear) => c.sim('/sim/log' + (clear ? '?clear=1' : ''));
    // what each step is said to have come to: read in one go, so that a list being drawn afresh cannot be caught halfway
    // What the page says of each step of the last run. The page writes down how the last step went a moment after it has
    // told the program that the run is over: a step with nothing against it yet is looked at again, briefly.
    const said = async () => {
      let r = [];
      for (let i = 0; i < 5; i++) {
        r = await pg.evaluate(() => [...document.querySelectorAll('.hu-step')].map((e) => { const r = e.querySelector('.hu-r'); return r ? r.textContent : ''; }));
        if (r.every((t) => t)) break;
        await sleep(120);
      }
      return r;
    };
    const cls = async (i) => (await pg.locator('.hu-step').nth(i).locator('.hu-r').getAttribute('class')) || '';
    const sum = (log) => log.filter((e) => e.wheel).reduce((a, e) => a + e.dy, 0);
    const waitFor = async (fn, ms = 8000, every = 20) => { for (const end = Date.now() + ms; ; await sleep(every)) { if (await fn()) return true; if (Date.now() > end) return false; } };
    let s, log, r;

    /* ------------------------------------------------------------ a macro from r10 */
    console.log('\nA MACRO FROM R10: A TURN WITH NO DISTANCE TO IT');
    s = await c.state();
    check('the program says it is r30', s.rev === 'r30', s.rev);
    check('an r10 macro is loaded, its turn as it was', s.steps.length === 1 && s.steps[0].wheel.dy === -360 && s.steps[0].wheel.px === undefined, s.steps);
    check('the page says the distance was not measured', /HOW FAR THE PAGE WENT WAS NOT MEASURED/.test((await pg.locator('.hu-step').allInnerTexts())[0]));
    await put('tall', 'ease=240'); await hands(true); await play(0); s = await ended(); log = await hands(); r = await said();
    check('it is played as r10 played it: three notches, a notch at a time', !!s && s.last.ok === true && log.filter((e) => e.wheel).map((e) => e.dy).join() === '-120,-120,-120', log);
    check('and the run says how far the page went for it', /^WHEEL · 300 PX$/.test(r[0]) && (await rest()) === 300, r);

    /* ------------------------------------------------------------ recording: the distance */
    console.log('\nRECORDING: HOW FAR THE PAGE WENT');
    await put('tall', 'ease=240');
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 3, ms: 40 });                                   // 1  three notches on a page that glides
    s = await measured(0);
    check('a turn on a gliding page: 3 notches, 300 px', !!s && s.steps[0].wheel.px === 300 && s.steps[0].wheel.dy === -360, s && s.steps[0].wheel);
    await sleep(500);
    await wheel(AT.x, AT.y, { dy: 120, n: 1 });                                            // 2  one back up
    s = await measured(1);
    check('a turn the other way: 1 notch, 100 px', !!s && s.steps[1].wheel.px === 100 && s.steps[1].wheel.dy === 120, s && s.steps[1].wheel);
    await sleep(500);
    await wheel(OFF.x, OFF.y, { dy: -120, n: 2, ms: 30 });                                 // 3  beside the page: nothing scrolls there
    s = await measured(2);
    check('a turn over what does not scroll: the page did not move', !!s && s.steps[2].wheel.px === 0, s && s.steps[2].wheel);
    await sleep(500);
    await key(VK.CTRL, 600); await sleep(120); await wheel(AT.x, AT.y, { dy: -120, n: 2, ms: 30 }); await sleep(800);   // 4  under Ctrl: this page scrolls for it all the same
    await wheel(AT.x, AT.y, { dx: 120, n: 2, ms: 30 }); await sleep(700);                  // 5  sideways
    s = await c.state();
    check('a turn under Ctrl that moves the page is measured like any other; a sideways one is not', s.steps.length === 5 && s.steps[3].wheel.px === 200 && JSON.stringify(s.steps[3].mods) === '["ctrl"]' && s.steps[4].wheel.px === undefined, s.steps.map((x) => x.wheel));
    s = await endRec();
    check('five turns in all, and where the page stands is where they left it', s.steps.length === 5 && (await rest()) === 400, [s.steps.length, await rest()]);
    let m = await c.macro();
    check('the distance is in the macro on disk', m.rev === 'r30' && m.steps[0].wheel.px === 300 && m.steps[2].wheel.px === 0 && !('px' in m.steps[4].wheel) && !('blind' in m.steps[0].wheel), m.steps.map((x) => x.wheel));
    check('and the macro says what it is', /how far the page/i.test(m.note), m.note);
    const rows = await pg.locator('.hu-step').allInnerTexts();
    check('the page: a measured turn says how far the page went', /DOWN 3 NOTCHES\s+·\s+THE PAGE WENT 300 PX/.test(rows[0]) && /THE PAGE DID NOT MOVE/.test(rows[2]) && !/PAGE/.test(rows[4]), [rows[0], rows[2], rows[4]]);

    await put('tall', 'ease=0');
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 5, ms: 50 });                                   // a page that jumps
    s = await measured(0);
    check('a page that jumps there at once: 5 notches, 500 px', !!s && s.steps[0].wheel.px === 500, s && s.steps[0].wheel);
    await sleep(600);
    await wheel(AT.x, AT.y, { dy: -240, n: 2, ms: 30 });                                   // a wheel that sends two notches in a move
    s = await measured(1);
    check('a wheel that sends two notches in one move: 4 notches, 400 px', !!s && s.steps[1].wheel.px === 400 && s.steps[1].wheel.dy === -480 && s.steps[1].wheel.n === 2, s && s.steps[1].wheel);
    await sleep(600);
    await wheel(AT.x, AT.y, { dy: -240, n: 3, ms: 30 }); await sleep(1300);                // and a jump of nearly the whole window between two frames
    s = await endRec();
    check('a page that jumps further than the camera can follow: the turn is kept, with no distance', s.steps.length === 3 && s.steps[2].wheel.dy === -720 && s.steps[2].wheel.px === undefined, s.steps.map((x) => x.wheel));

    await put('tall', 'ease=900');                                                          // a page that takes its time
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 3, ms: 40 }); await sleep(560);                 // the hand comes back for more while the page is still moving
    await wheel(AT.x, AT.y, { dy: -120, n: 2, ms: 30 });
    s = await c.until((s) => s.steps[0] && s.steps[0].wheel.px === 500, 8000);                // the last pixel of a slow glide comes late: the distance is kept open for it
    check('the wheel turned again while the page is still on its way: one turn, one distance', !!s && s.steps.length === 1 && s.steps[0].wheel.dy === -600, s ? s.steps.map((x) => x.wheel) : (await c.state()).steps.map((x) => x.wheel));
    await endRec();

    await put('tall', 'ease=0');
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 2, ms: 30 }); await sleep(900);                 // at rest, and then again: two turns
    await wheel(AT.x, AT.y, { dy: -120, n: 2, ms: 30 });
    s = await measured(1);
    check('the wheel turned again once the page has come to rest: two turns, each with its distance', !!s && s.steps.length === 2 && s.steps[0].wheel.px === 200 && s.steps[1].wheel.px === 200, s && s.steps.map((x) => x.wheel));
    await endRec();

    const end = tall.tall.h - WIN.h;
    await put('tall', 'ease=200'); await page('off=' + (end - 150));
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 4, ms: 40 });                                   // the page runs out
    s = await measured(0);
    check('a page that runs out: 4 notches, and only the 150 px there were', !!s && s.steps[0].wheel.px === 150, s && s.steps[0].wheel);
    await sleep(600);
    await wheel(AT.x, AT.y, { dy: -120, n: 2, ms: 30 });                                   // and has no more
    s = await measured(1);
    check('a turn at the end of the page: it did not move', !!s && s.steps[1].wheel.px === 0, s && s.steps[1].wheel);
    await endRec();

    await put('tall', 'ease=0&per=120&line=40');                                            // a program that scrolls by lines: three to the notch
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 2, ms: 30 });
    s = await measured(0);
    check('a page that goes by lines: 2 notches, 6 lines, 240 px', !!s && s.steps[0].wheel.px === 240, s && s.steps[0].wheel);
    await endRec();

    await put('tall', 'ease=300');
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 3, ms: 30 }); await sleep(150);
    await put('other');                                                                     // the page is another page before it has come to rest
    await sleep(1500);
    s = await endRec();
    check('a page that changes under the turn: kept, with no distance', s.steps.length === 1 && s.steps[0].wheel.px === undefined && s.steps[0].wheel.dy === -360, s.steps.map((x) => x.wheel));

    await put('blank', 'ease=0');
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 3, ms: 30 }); await sleep(1300);
    s = await endRec();
    check('a turn over a page with nothing on it: nothing moved that the camera could see', s.steps.length === 1 && s.steps[0].wheel.px === 0, s.steps.map((x) => x.wheel));

    await put('tall', 'ease=600');
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 5, ms: 40 }); await sleep(260);
    await down(OFF.x, OFF.y); await sleep(1200);                                           // a click before the page has got there
    s = await endRec();
    check('a click while the page is still moving: the turn keeps what it had got to', s.steps.length === 2 && s.steps[0].wheel.px > 40 && s.steps[0].wheel.px < 500, s.steps.map((x) => x.wheel || x.button));

    const FILM = 'film=40,500,820,260';                                                     // a film on the page: across the whole band, and well over a third of the window high
    await put('tall', 'ease=240&' + FILM);
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 3, ms: 40 });
    s = await measured(0);
    check('a film playing on the page: the turn is measured all the same', !!s && s.steps[0].wheel.px === 300, s && s.steps[0].wheel);
    await sleep(900);
    await wheel(AT.x, AT.y, { dy: -120, n: 2, ms: 30 });
    s = await measured(1);
    check('and so is the next, with the film still playing while the page is at rest', !!s && s.steps[1].wheel.px === 200, s && s.steps[1].wheel);
    await endRec();
    await put('tall', 'ease=240&per=60&' + FILM); await hands(true); await play(0); s = await ended(); r = await said();
    check('on a run too: the page is put where it was, film or no film', !!s && s.last.ok && Math.abs((await rest()) - 500) <= 2 && r.every((t) => /AS RECORDED/.test(t)), [await rest(), r]);
    await put('tall', 'ease=240&film=0,0,900,' + tall.tall.h);                              // nothing but film
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 3, ms: 40 }); await sleep(1500);
    s = await endRec();
    check('a page that is all film: the turn is kept, with no distance', s.steps.length === 1 && s.steps[0].wheel.px === undefined, s.steps.map((x) => x.wheel));

    /* ------------------------------------------------------------ a run: the page goes as far again */
    console.log('\nA RUN: THE PAGE GOES AS FAR AGAIN');
    const record3 = async () => {                       // three notches down, then two, then one back: 300, 200, 100
      await put('tall', 'ease=240'); await rec();
      await wheel(AT.x, AT.y, { dy: -120, n: 3, ms: 40 }); await measured(0); await sleep(700);
      await wheel(AT.x, AT.y, { dy: -120, n: 2, ms: 30 }); await measured(1); await sleep(700);
      await wheel(AT.x, AT.y, { dy: 120, n: 1 }); await measured(2); await sleep(300);
      return endRec();
    };
    s = await record3();
    check('recorded: 300 px down, 200 down, 100 back', s.steps.map((x) => x.wheel.px).join() === '300,200,100' && (await rest()) === 400, s.steps.map((x) => x.wheel));

    await put('tall', 'ease=240'); await hands(true); await play(0); s = await ended(); log = await hands(); r = await said();
    check('the same page: the wheel is turned as it was, and no further', !!s && s.last.ok === true && log.filter((e) => e.wheel).map((e) => e.dy).join() === '-120,-120,-120,-120,-120,120', log.filter((e) => e.wheel).map((e) => e.dy));
    check('the page is where the recording left it', (await rest()) === 400, await rest());
    check('each turn says the page went as far as recorded', /^WHEEL · 300 PX AS RECORDED$/.test(r[0]) && /^WHEEL · 200 PX AS RECORDED$/.test(r[1]) && /^WHEEL · 100 PX AS RECORDED$/.test(r[2]), r);
    check('and the run ends without complaint', /^RAN ALL 3 STEPS$/.test(s.last.msg), s.last.msg);

    await put('tall', 'ease=240&per=60'); await hands(true); await play(0); s = await ended(); log = await hands(); r = await said();
    check('a notch is worth less than it was (60 px, not 100): the wheel is turned on until the page is there', !!s && s.last.ok && (await rest()) === 400 && sum(log) < -480, [await rest(), sum(log)]);
    check('and the step says so', /^WHEEL · 300 PX AS RECORDED · \d MORE TURNS?$/.test(r[0]), r);

    await put('tall', 'ease=240&per=170'); await hands(true); await play(0); s = await ended(); log = await hands(); r = await said();
    check('a notch is worth more (170 px): the wheel is turned back until the page is there', !!s && s.last.ok && Math.abs((await rest()) - 400) <= 2 && log.some((e) => e.wheel && e.dy > 0 && e.dy < 120), [await rest(), log.filter((e) => e.wheel).map((e) => e.dy)]);
    check('to the pixel, or as good as', r.slice(0, 3).every((t) => /AS RECORDED/.test(t)), r);

    await put('tall', 'ease=0&per=33'); await hands(true); await play(0); s = await ended(); r = await said();
    check('a page that jumps, a notch worth a third: still there', !!s && s.last.ok && Math.abs((await rest()) - 400) <= 2, [await rest(), r]);

    await put('tall', 'ease=240&deaf=1300'); await hands(true); await play(0); s = await ended(); log = await hands(); r = await said();
    check('a page that is not there yet when the wheel turns: the turn is made again, and the page ends where it should', !!s && s.last.ok && (await rest()) === 400 && sum(log) <= -720, [await rest(), sum(log), r]);

    await put('tall', 'ease=200&reach=' + (WIN.h + 180)); await hands(true); await play(0); s = await ended(); log = await hands(); r = await said();
    check('a page shorter than it was: the turn says how far it got, and that it would go no further', /^WHEEL · 180 OF 300 PX, NO FURTHER$/.test(r[0]) && /sk/.test(await cls(0)), [r, await cls(0)]);
    check('the run goes on all the same, and says so at the end', !!s && s.last.ok === true && /RAN ALL 3 STEPS — \d TURNS? OF THE WHEEL DID NOT TAKE THE PAGE AS FAR AS RECORDED/.test(s.last.msg), s && s.last.msg);

    await put('tall', 'ease=200&reach=' + (WIN.h + 180) + '&grow=1100'); await hands(true); await play(0); s = await ended(); r = await said();
    check('a page that is short at first and then has more: the wheel is turned on when there is more', /AS RECORDED/.test(r[0]) && Math.abs((await rest()) - 400) <= 2, [r, await rest()]);

    await put('tall', 'ease=0&per=300&line=100'); await hands(true); await play(0); s = await ended(); r = await said();
    check('a page that goes a hundred pixels at a step: every turn lands on its step', !!s && s.last.ok && (await rest()) === 400 && r.every((t) => /AS RECORDED/.test(t)), [await rest(), r]);

    await put('tall', 'ease=0&per=210&line=70'); await hands(true); await play(0); s = await ended(); r = await said();
    check('a page whose steps do not fit: as near as its steps allow, and it says how near', !!s && s.last.ok && /^WHEEL · (280|350) OF 300 PX/.test(r[0]) && Math.abs((await rest()) - 400) <= 140, [await rest(), r]);

    await put('blank', 'ease=0'); await hands(true); await play(0); s = await ended(); log = await hands(); r = await said();
    check('a page that never moves: the turn is made three times, then let be', log.filter((e) => e.wheel && e.dy === -120).length === 9 + 6 && /^WHEEL · PAGE DID NOT MOVE$/.test(r[0]) && /no/.test(await cls(0)), [log.filter((e) => e.wheel).map((e) => e.dy).join(), r]);

    await put('tall', 'ease=300'); await hands(true); await play(0);
    await waitFor(async () => (await hands()).some((e) => e.wheel));
    await sleep(120); await put('other');
    s = await ended(); r = await said();
    check('a page that turns into another under the turn: said, and the run goes on', !!s && s.last.ok === true && /^WHEEL · (NOT MEASURED|ABOUT \d+( OF \d+)? PX, PART NOT SEEN)/.test(r[0]) && /sk/.test(await cls(0)), r);

    /* ------------------------------------------------------------ a turn that was at the end of its page */
    await put('tall', 'ease=200'); await page('off=' + (end - 150));
    await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: 4, ms: 40 }); await measured(0);
    s = await endRec();
    await put('tall', 'ease=200'); await page('off=1000'); await hands(true); await play(0); s = await ended(); r = await said();
    check('a turn that ran out of page in the recording: on a page with room, it still goes only as far as it went', (await rest()) === 1150 && /^WHEEL · 150 PX AS RECORDED/.test(r[0]), [await rest(), r]);

    /* ------------------------------------------------------------ a click after a turn */
    console.log('\nA CLICK AFTER A TURN');
    const link = tall.tall.links.find((l) => l.y > WIN.h + 250 && l.y < WIN.h + 500);       // a link that is below the window until the page is scrolled
    const up = Math.ceil((link.y - WIN.h + 200) / 100) * 100;                                 // so many pixels bring it well into view
    await put('tall', 'ease=240'); await rec();
    await wheel(AT.x, AT.y, { dy: -120, n: up / 100, ms: 60 }); await measured(0); await sleep(700);
    await down(WIN.x + link.x, WIN.y + link.y - up); await sleep(400);                        // on the link
    await down(WIN.x + 600, WIN.y + link.y - up + 4); await sleep(400);                       // and on nothing: a bare point beside it
    await allRead(3);
    s = await endRec();
    check('recorded: a turn, a click on a link, a click on a bare point', s.steps.length === 3 && s.steps[0].wheel.px === up && s.steps[1].what && s.steps[1].what.text === link.text, [s.steps[0].wheel, s.steps[1].what && s.steps[1].what.text]);
    for (const per of [100, 60, 170]) {
      await put('tall', 'ease=240&per=' + per); await hands(true); await play(0); s = await ended(); log = await hands();
      const clicks = log.filter((e) => e.button === 'left');
      check(`a notch worth ${per} px: the link is clicked where it stands, and the bare point is the same spot on the page`, !!s && s.last.ok && clicks.length === 2 && Math.abs(clicks[0].y - (WIN.y + link.y - (await rest()))) <= 3 && Math.abs((await rest()) - up) <= 2 && Math.abs(clicks[1].y - (WIN.y + link.y - up + 4)) <= 3, [await rest(), clicks.map((e) => [e.x, e.y])]);
    }

    /* ------------------------------------------------------------ the wait before a turn */
    console.log('\nTHE WAIT BEFORE A TURN');
    await put('tall', 'ease=0'); await rec();
    await down(OFF.x, OFF.y); await sleep(3200);                                             // a click, and the page takes three seconds to be there
    await wheel(AT.x, AT.y, { dy: -120, n: 2, ms: 30 }); await measured(1); await sleep(5000);
    await wheel(AT.x, AT.y, { dy: -120, n: 1 }); await measured(2);                         // a long look, and another turn
    await allRead(3);
    s = await endRec();
    check('recorded: a click, three seconds, a turn, five seconds, a turn', s.steps.length === 3 && s.steps[1].gap >= 3000 && s.steps[2].gap >= 5000, s.steps.map((x) => x.gap));
    await put('tall', 'ease=0'); await hands(true); await play(0);
    const seen = {};
    for (const t0 = Date.now(); Date.now() - t0 < 20000; await sleep(25)) {
      const lg = await hands(); const now = Date.now();
      if (!seen.click && lg.some((e) => e.button === 'left')) seen.click = now;
      const w = lg.filter((e) => e.wheel);
      if (!seen.w1 && w.length >= 1) seen.w1 = now;
      if (!seen.w2 && w.length >= 3) { seen.w2 = now; break; }
    }
    s = await ended();
    check('a turn after a click waits as long as it waited in the recording', seen.w1 - seen.click >= 2700 && seen.w1 - seen.click < 5000, seen.w1 - seen.click);
    check('a turn after a turn does not: the long look is cut short as before', seen.w2 - seen.w1 < 3800, seen.w2 - seen.w1);

    /* ------------------------------------------------------------ stopping in the middle */
    await put('tall', 'ease=240&per=20'); await hands(true); await play(0);                  // a notch worth a fifth: many more turns to make
    await waitFor(async () => (await hands()).filter((e) => e.wheel).length >= 3);
    await sleep(500); await key(VK.F5);
    s = await ended(); const n1 = (await hands()).filter((e) => e.wheel).length; await sleep(900); const n2 = (await hands()).filter((e) => e.wheel).length;
    check('a function key stops a run in the middle of putting a page right, and the wheel is let be', !!s && s.last.ok === false && /stopped with F5/.test(s.last.msg) && n1 === n2, [s && s.last, n1, n2]);

    /* ------------------------------------------------------------ a real browser under the wheel */
    console.log('\nA REAL BROWSER UNDER THE WHEEL');
    // A feed as a browser draws and scrolls it - a bar that stays put, a column beside it that does not move, cards that
    // light up under the cursor, a film that never stands still - stands in for the screen: what it shows is put on
    // the stand-in screen many times a second, and what the hands do to the wheel is done to it. A notch is worth
    // what the test says it is worth, as a setting of Windows would have it. The page glides to where the wheel sends
    // it, as a browser on Windows does; a browser driven by a test jumps there at once, which is tried as well.
    await page('clear=1'); await hands(true);
    const rctx = await br.newContext({ viewport: { width: 1280, height: 720 }, deviceScaleFactor: 1 });
    const rp = await rctx.newPage();
    await rp.setContent(feedHtml(21));
    await rp.evaluate(() => {
      const el = document.scrollingElement; let to = 0, going = false;
      window.glide = (d) => {
        to = Math.max(0, Math.min(el.scrollHeight - innerHeight, to + d));
        if (going) return;
        going = true;
        const step = () => { const left = to - el.scrollTop; if (Math.abs(left) < 1.5) { el.scrollTop = to; going = false; return; } el.scrollTop += left * 0.22 + Math.sign(left); requestAnimationFrame(step); };
        requestAnimationFrame(step);
      };
      window.put = (y) => { to = y; el.scrollTop = y; };
    });
    const RAT = { x: 560, y: 420 };
    await rp.mouse.move(RAT.x, RAT.y); await sleep(300);
    const top = () => rp.evaluate('Math.round(document.scrollingElement.scrollTop)');
    const live = { on: true, at: 0, worth: 100, deaf: 0, n: 0, jump: false };
    const turnPage = (px) => live.jump ? rp.mouse.wheel(0, px) : rp.evaluate('glide(' + px + ')');
    const pump = (async () => {
      while (live.on) {
        const lg = await hands();
        if (lg.length < live.at) live.at = 0;                                                // the log was emptied
        for (; live.at < lg.length; live.at++) { const e = lg[live.at]; if (e.wheel && e.dy && Date.now() > live.deaf) await turnPage(-e.dy / 120 * live.worth); }
        const f = L.path.join(dir, 'live' + (live.n++ % 2) + '.png');
        await rp.screenshot({ path: f });
        await c.sim('/sim/screen?png=' + enc(f));
        await sleep(5);
      }
    })();
    const turnBoth = async (notches) => { for (let i = 0; i < Math.abs(notches); i++) { await wheel(RAT.x, RAT.y, { dy: notches < 0 ? -120 : 120 }); await turnPage(notches < 0 ? live.worth : -live.worth); await sleep(12); } };
    const still = async () => { let a = -1; for (let i = 0; i < 60; i++) { const t = await top(); if (t === a) return t; a = t; await sleep(250); } return a; };
    // The stand-in screen is a third as high as the screen this is meant for, and shows the browser a few times a
    // second. A notch is made worth 60 px here, so that a turn takes the page as far across this screen between two
    // frames as it would across a real one.
    live.worth = 60;
    await sleep(600);
    await rec();
    await turnBoth(-3); s = await measured(0, 8000); await sleep(900);
    await turnBoth(-4); s = await measured(1, 8000); await sleep(900);
    await turnBoth(2); s = await measured(2, 8000); await sleep(600);
    s = await endRec();
    const there = await still();
    check('recorded off a real browser: 180 px down, 240 down, 120 back - what the browser itself says it scrolled', s.steps.length === 3 && s.steps.map((x) => x.wheel.px).join() === '180,240,120' && there === 300, [s.steps.map((x) => x.wheel), there]);
    for (const worth of [60, 37, 93]) {
      await rp.evaluate('put(0)'); await sleep(500);
      live.worth = worth; await hands(true); await play(0); s = await ended(60000); r = await said();
      const got = await still();
      // Where the camera loses the page for a moment - on this small screen it can - that part of the way is reckoned,
      // and the turn says so: the page is still to end where it should, give or take what one frame's worth of reckoning is off by.
      const seenAll = r.every((t) => /AS RECORDED/.test(t));
      check(`on a run, a notch worth ${worth} px: the browser ends where the recording left it`, !!s && s.last.ok && Math.abs(got - 300) <= (seenAll ? 2 : 12) && r.every((t) => /AS RECORDED|ABOUT/.test(t)), [got, r]);
      if (!seenAll) console.log('        (part of the way reckoned: ' + r.join(' | ') + ')');
    }
    await rp.evaluate('put(0)'); await sleep(500);
    live.worth = 60; live.deaf = Date.now() + 2200; await hands(true); await play(0); s = await ended(60000); r = await said();
    check('a browser that takes no notice of the wheel at first: the turn is made again, and it ends where it should', !!s && s.last.ok && Math.abs((await still()) - 300) <= 2, [await still(), r]);
    // the same browser, jumping: what a wheel sends it, it has gone by the next frame
    await rp.evaluate('put(0)'); await sleep(500);
    live.jump = true; live.worth = 100; live.deaf = 0;
    await rec();
    await turnBoth(-2); await sleep(1300);
    await turnBoth(-4); await sleep(1500);                                                   // more than half the window in one go
    await turnBoth(3); await sleep(1500);
    s = await endRec();
    const jumped = await still(), px = s.steps.map((x) => x.wheel.px);
    check('a browser that jumps: a turn is measured right, or not at all - never wrong', s.steps.length === 3 && jumped === 300 && [200, 400, 300].every((v, i) => px[i] === v || px[i] === undefined), [px, jumped]);
    console.log('        (measured: ' + px.map((v) => v === undefined ? 'no' : v).join(', ') + ')');
    live.on = false; await pump; await rctx.close();

    check('the page raised no error of its own', pageErrors.length === 0, pageErrors.slice(0, 3));
  } finally {
    if (ctx) await ctx.close();
    sim.proc.kill(); await br.close();
  }
  const t = L.tally();
  console.log(`\n${t.pass} passed, ${t.fail} failed` + (t.fail ? ':\n  ' + t.fails.join('\n  ') : ''));
  if (t.fail) { console.log('--- program log (tail)\n' + sim.log().split('\n').slice(-60).join('\n')); process.exit(1); }
})().catch((e) => { console.error(e); process.exit(2); });
