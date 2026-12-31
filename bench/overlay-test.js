// HUELLA r30 on the stand-in screen: the overlay. The real page in a real browser reads the stand-in screen; the
// stand-in paints the overlay's marks into every picture its camera takes, as the real camera has the real overlay
// in its own. What is asked here: that every zone gets its box and its number; that another program's picture of the
// screen has them in it and this program's own frames have not; that a mark comes down the moment the screen changes
// under it and no sooner; that it is out of the way of a mouse on the move, with every mark kept and watched, and
// back when the mouse has come to rest; that it stands aside for a recording and a run; that a thing with no print of
// its own is given the name the software has for it - the stand-in is asked in Windows' place - and that no name
// costs a number; that the legend lists them where nothing else stands, and gets out of the way; that with HOVER on
// the pointer goes round what still has no name - the stand-in brings a label up under a pointer at rest - and reads
// what comes up, moves nothing but the pointer, and leaves the mouse to any hand that takes it; and that it says so,
// and stops, should its own camera ever fail to be kept from it.
// Run through run.sh, which builds the stand-in first:  ./run.sh <the source> sim
const L = require('./lib.js'), S = require('./screens.js');
const { sleep, check } = L;
const enc = encodeURIComponent;
const VK = { L: 1, F5: 116 };

(async () => {
  const br = await L.browser();
  const at = {};
  for (const k of Object.keys(S)) at[k] = await L.screenshot(br, S[k], L.path.join(L.WORK, 'screens', k + '.png'));
  const png = (k) => L.path.join(L.WORK, 'screens', k + '.png');
  const A = at.a, B = at.b, E = at.e, I = at.i;
  try { L.fs.unlinkSync(L.path.join(L.WORK, 'huella-macro.json')); } catch (e) {}

  const port = 9394, sim = L.startSim(L.path.join(L.WORK, 'huella-sim'), port, png('a'), L.WORK);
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
    // a watch on the reader, for the whole of the test: does it ever read print that is one of the overlay's own numbers -
    // the whole of one, or the half of one before its comma? (No screen of this test has a number standing by itself.)
    await pg.evaluate(() => { window.__own = 0; setInterval(() => { const v = window.HUELLA.view(); if (v && v.zones.some((z) => /^\d{1,5}(,\d{1,5})?(\s|$)/.test(z.text || ''))) window.__own++; }, 40); });

    const over = (q = '') => c.sim('/sim/overlay' + q);
    const until = async (fn, ms = 8000, q = '') => { const end = Date.now() + ms; for (;;) { const o = await over(q); let v = false; try { v = fn(o); } catch (e) {} if (v) return o; if (Date.now() > end) return null; await sleep(25); } };
    const watch = async (ms, q, fn) => { const end = Date.now() + ms; while (Date.now() < end) { fn(await over(q), Date.now()); await sleep(8); } };
    const standing = (n = 1, ms = 9000) => until((o) => o.up && o.going === 0 && o.marks.length >= n && o.marks.every((m) => m.live), ms, '?items=1');
    const zones = () => pg.evaluate(() => window.HUELLA.view().zones.map((z) => ({ box: [z.x0, z.y0, z.x1, z.y1], x: z.x, y: z.y, type: z.type, text: z.text || '' })));
    const screen = (k) => c.sim('/sim/screen?png=' + enc(png(k)));
    const down = (x, y, vk = VK.L, ms = 60) => c.sim(`/sim/down?x=${x}&y=${y}&vk=${vk}&ms=${ms}`);
    const key = async (vk, ms = 60) => { const r = await c.sim(`/sim/down?vk=${vk}&ms=${ms}`); await sleep(ms + 80); return r; };
    const near = (a, b, d = 3) => Math.abs(a - b) <= d;
    const by = (o, p, type) => o.marks.find((m) => near(m.x, p.x) && near(m.y, p.y) && (!type || m.type === type));
    const within = (o, el) => o.marks.find((m) => m.x >= el.x0 && m.x <= el.x1 && near(m.y, el.y, 4));      // a line of print that does not fill the thing it is written in
    const meet = (a, b) => a[0] < b[0] + b[2] && b[0] < a[0] + a[2] && a[1] < b[1] + b[3] && b[1] < a[1] + a[3];
    const boxOf = (m) => [m.box[0], m.box[1], m.box[2] - m.box[0] + 1, m.box[3] - m.box[1] + 1];
    const ringed = (o, m) => !!o.rects && o.rects.some((r) => r[0] === m.box[0] - 4 && r[1] === m.box[1] - 4 && r[3] === 3);   // the top of its ring is on the screen
    const same = (a, b) => !!a && !!b && a.length === 3 && b.length === 3 && a.every((v, i) => v === b[i]);
    const same4 = (a, b) => a.length === 4 && b.length === 4 && a.every((v, i) => v === b[i]);
    const label = () => pg.locator('#huOver').innerText();
    // The page hears of a change a moment after the program does - it asks, as this test asks. So what the page says is
    // waited for, a little while, and not read off the instant the program has said it.
    const says = async (sel, re, ms = 3000) => { for (const end = Date.now() + ms; ; await sleep(40)) { const t = (await pg.locator(sel).innerText()).trim(); if (re.test(t) || Date.now() > end) return t; } };
    const WHITE = [255, 255, 255], GREEN = [0x1F, 0x7A, 0x33];

    /* ------------------------------------------------------------ off, until it is switched on */
    console.log('\nOFF UNTIL IT IS SWITCHED ON');
    let s = await c.state(), o = await over();
    check('the program says it is r30', s.rev === 'r30', s.rev);
    check('the overlay starts switched off, and the camera with it', s.overlay.on === false && s.camera === 'off' && s.mode === 'idle', [s.overlay, s.camera]);
    check('nothing of it is on the screen', o.up === false && o.marks.length === 0 && o.patches === 0);
    check('the page has an OVERLAY button that says OFF', /OVERLAY\s+OFF/.test(await label()) && await pg.locator('#huOver').getAttribute('aria-pressed') === 'false', await label());
    check('with the size of its print beside it: digits 10 px tall on this display', /TYPE 10 PX/.test(await pg.locator('#huOverSize').innerText()) && s.overlay.size === 0 && s.overlay.px === 10, s.overlay);
    check('and the kind of window it is to be: one that every click goes through, to begin with', s.overlay.solid === false && /CLICKS GO THROUGH\s+YES · SOME SCREENSHOTS LEAVE IT OUT/.test(await pg.locator('#huOverThru').innerText()) && await pg.locator('#huOverThru').getAttribute('aria-pressed') === 'true', await pg.locator('#huOverThru').innerText());

    /* ------------------------------------------------------------ switched on, on the page */
    console.log('\nSWITCHED ON, ON THE PAGE');
    await pg.click('#huOver');
    s = await c.until((s) => s.overlay.on && s.camera === 'ok', 5000);
    check('OVERLAY on the page switches it on, and the camera looks though nothing else is on', !!s && s.mode === 'idle', s && [s.overlay.on, s.camera, s.mode]);
    o = await standing();
    let zs = await zones();
    check('every zone the reader found has its box', !!o && o.marks.length === zs.length && o.marks.length === 15 && o.marks.every((m) => zs.some((z) => same4(z.box, m.box) && z.type === m.type)), o && [o.marks.length, zs.length]);
    check('each number names the middle of its box in real pixels of the screen: the point LINCE gives', !!o && o.marks.every((m) => { const z = zs.find((z) => same4(z.box, m.box)); return z && m.x === z.x && m.y === z.y && m.text === z.x + ',' + z.y; }), o && o.marks.map((m) => m.text));
    const mShow = o && by(o, A.showall, 'button'), mJob = o && [A.job0, A.job1, A.job2].map((p) => by(o, p, 'link'));
    check('the button and the three links are among them, where the page drew them', !!mShow && mJob.every(Boolean), [mShow && mShow.text, mJob.map((m) => m && m.text)]);
    check('on a screen with room, every box stands and has its number', !!o && o.marks.every((m) => m.live && m.tag[2] > 0));
    check('no number stands on a zone, on another number, or off the screen', !!o && o.marks.every((m, i) => m.tag[0] >= 0 && m.tag[1] >= 0 && m.tag[0] + m.tag[2] <= 1280 && m.tag[1] + m.tag[3] <= 720
      && o.marks.every((n, j) => j === i || (!meet(m.tag, n.tag) && !meet(m.tag, boxOf(n))))));
    check('and nothing at all is drawn on, or within two pixels of, a point a number names', !!o && o.rects.length > 0 && o.marks.every((m) => !o.rects.some((r) => m.x >= r[0] - 2 && m.x < r[0] + r[2] + 2 && m.y >= r[1] - 2 && m.y < r[1] + r[3] + 2)));
    check('the shape the window is cut to covers what is drawn, pixel for pixel', !!o && o.shape === true);
    check('and the window stops a row short of the foot of the screen: one that covers it all is a program run full screen to Windows', !!o && !!o.win && o.win[0] === 1280 && o.win[1] === 719
      && o.rects.every((r) => r[1] + r[3] <= 719), o && o.win);
    let lbl = await says('#huOver', /OVERLAY\s+ON · 15 BOXES/), note = await says('#huOverNote', /found 15 zones: each has its box, 15 of them with their numbers/);
    check('the page says it is on, and how many boxes stand', /OVERLAY\s+ON · 15 BOXES/.test(lbl) && await pg.locator('#huOver').getAttribute('aria-pressed') === 'true', lbl);
    check('and what the program made of the reading', /found 15 zones: each has its box, 15 of them with their numbers/.test(note), note);

    /* ------------------------------------------------------------ in other programs' pictures, out of this one's */
    console.log('\nIN EVERYBODY’S PICTURES BUT ITS OWN');
    let p = await over(`?at=${mShow.x},${mShow.box[1] - 2}`), q = await over(`?at=${mShow.tag[0] + 1},${mShow.tag[1] + 1}`);
    check('another program’s picture of the screen has the box in it, and the number', same(p.other, GREEN) && same(q.other, GREEN), [p.other, q.other]);
    check('the frame this program hands its own reader has neither', same(p.own, WHITE) && same(q.own, WHITE), [p.own, q.own]);
    s = await c.until((s) => s.overlay.seen === true, 4000);
    note = await says('#huOverNote', /has the overlay in its picture/);
    check('though its camera had the overlay in the picture: it says so', !!s && /has the overlay in its picture/.test(note), [s && s.overlay.seen, note]);
    const r0 = await pg.evaluate(() => window.HUELLA.read()), o0 = await over();
    await sleep(2500);
    const r1 = await pg.evaluate(() => window.HUELLA.read()), o1 = await over();
    check('with the screen still, nothing is read again and nothing drawn again: the reader never sees a mark', r1.n === r0.n && o1.frames === o0.frames && o1.draws === o0.draws && o1.gen === o0.gen, [r0, r1, o0.frames, o1.frames, o0.draws, o1.draws]);
    await over('?png=' + enc(L.path.join(L.WORK, 'overlay-list.png')));
    check('a picture of the screen as another program sees it is kept, to be looked at', L.fs.statSync(L.path.join(L.WORK, 'overlay-list.png')).size > 2000);

    /* ------------------------------------------------------------ the screen changes */
    console.log('\nTHE SCREEN CHANGES');
    const mJobs = o.marks.find((m) => m.type === 'text' && m.y < 56);          // the word in the top bar: it does not move
    let t0 = Date.now(), gone = 0, kept = true, wrong = 0, n = 0;
    await screen('b');                                                         // the list and the pane a hundred pixels further down
    await watch(1500, '?items=1', (w, t) => {
      n++;
      if (!gone && !ringed(w, mShow)) gone = t;
      if (gone && ringed(w, mShow)) wrong++;                                   // back where the button no longer is
      if (!ringed(w, mJobs)) kept = false;
    });
    check('a mark over something that has moved is off the screen within a third of a second', gone > 0 && gone - t0 <= 350, [gone - t0, n]);
    check('and does not come back there', wrong === 0, wrong);
    check('what has not moved keeps its mark all the while', kept);
    o = await standing(15);
    const mShowB = o && by(o, B.showall, 'button');
    check('the next reading puts the mark up again where its thing stands now, with its new number', !!mShowB && mShowB.y === mShow.y + 100 && mShowB.text === mShow.x + ',' + (mShow.y + 100), mShowB);
    check('and all fifteen are back, each with the screen under it as it was read', !!o && o.marks.length === 15 && o.marks.every((m) => m.live) && !by(o, A.showall, 'button'));
    p = await over(`?at=${mShow.x},${mShow.box[1] - 2}`);
    check('nothing is left where the button was: not on the screen, not in the frame', same(p.other, WHITE) && same(p.own, WHITE), [p.other, p.own]);

    /* ------------------------------------------------------------ the mouse on the move */
    console.log('\nTHE MOUSE ON THE MOVE');
    const move = (x, y) => c.sim(`/sim/move?x=${x}&y=${y}`);
    // the mouse carried from one point to another the way a hand carries it: a little at a time, for so long
    const carry = async (x0, y0, x1, y1, ms) => { const n = Math.max(4, Math.round(ms / 12)); for (let i = 1; i <= n; i++) { await move(Math.round(x0 + (x1 - x0) * i / n), Math.round(y0 + (y1 - y0) * i / n)); await sleep(10); } };
    o = await standing(15);
    const was = { rects: o.rects.length, marks: o.marks.map((m) => m.text).join(' '), frames: o.frames, read: (await pg.evaluate(() => window.HUELLA.read())).n };
    await move(640, 600);                                                      // set down somewhere, in one go
    let hid = 0;
    await watch(600, '', (w) => { if (!w.up) hid++; });
    s = await c.state();
    check('a pointer set down somewhere in one go - the way a program places it - leaves the overlay where it is', hid === 0 && s.overlay.shut === false, [hid, s.overlay.shut]);
    const tremble = (async () => { for (let i = 0; i < 70; i++) { await move(640 + i % 2, 600 + (i >> 1) % 2); await sleep(8); } })();   // a pixel this way, a pixel that, a hundred times a second
    await watch(500, '', (w) => { if (!w.up) hid++; });
    await tremble;
    s = await c.state();
    check('nor does a pointer that trembles where it stands: it has not gone anywhere', hid === 0 && s.overlay.shut === false, [hid, s.overlay.shut]);
    t0 = Date.now(); gone = 0;
    let hand = carry(640, 600, 200, 400, 2400);                                // carried, and watched while it is
    await watch(600, '', (w, t) => { if (!gone && !w.up) gone = t; });
    s = await c.state(); o = await over('?items=1'); p = await over(`?at=${mShowB.x},${mShowB.box[1] - 2}`);
    check('a mouse carried across the screen, as a hand carries it, has the overlay out of its way at once', gone > 0 && gone - t0 <= 250, gone - t0);
    check('nothing of it is in another program’s picture then, nor in this program’s own frame', !!o && o.up === false && o.rects.length === 0 && same(p.other, WHITE) && same(p.own, WHITE), [o && o.up, o && o.rects.length, p.other, p.own]);
    check('but it is as much on as before: every mark is kept, and stands', !!s && s.overlay.on === true && s.overlay.shut === true && s.overlay.live === 15 && !!o && o.marks.length === 15 && o.marks.every((m) => m.live), s && [s.overlay.shut, s.overlay.live]);
    lbl = await says('#huOver', /ON · OUT OF THE MOUSE.S WAY/, 600);
    check('and the page says where it has gone', /ON · OUT OF THE MOUSE.S WAY/.test(lbl), lbl);
    hid = 0; n = 0;
    await watch(700, '', (w) => { n++; if (w.up) hid++; });
    check('and for as long as the mouse is carried about, nothing is drawn', hid === 0 && n > 10, [hid, n]);
    await hand;
    let rested = Date.now(), back = 0;
    await watch(1500, '?items=1', (w, t) => { if (!back && w.up && w.rects.length === was.rects) back = t; });
    check('when the mouse has come to rest the marks are back, all of them: after a moment’s rest, and no longer', back > 0 && back - rested >= 150 && back - rested <= 900, back - rested);
    o = await standing(15);
    let rd = (await pg.evaluate(() => window.HUELLA.read())).n;
    check('with nothing read again and no frame taken of any of it: the same marks, where they stood', !!o && o.marks.map((m) => m.text).join(' ') === was.marks && rd === was.read && o.frames === was.frames, [rd, was.read, o && o.frames, was.frames]);
    lbl = await says('#huOver', /ON · 15 BOXES/);
    check('and the page says they are back', /ON · 15 BOXES/.test(lbl), lbl);
    // The screen changes while the overlay is out of the way. Every mark is watched then as it was while it stood: the
    // one over something that has moved falls at the camera's next look - before any reading can say so - and is not
    // there when the overlay comes back.
    hand = carry(200, 400, 1000, 300, 1800);
    await sleep(350);
    let fell = false; wrong = 0;
    await screen('a');                                                         // the list and the pane back up where they were, with the mouse still on the move
    await watch(1200, '', (w) => { const m = w.marks.find((m) => same4(m.box, mShowB.box)); if (m && !m.live) fell = true; if (w.up) wrong++; });
    await hand;
    check('out of the way, every mark is still watched: the one over something that moves falls there and then, before the next reading', fell && wrong === 0, [fell, wrong]);
    wrong = 0; back = 0; kept = false;
    await watch(2500, '?items=1', (w, t) => { if (w.up && !back) { back = t; kept = ringed(w, mJobs); } if (ringed(w, mShowB)) wrong++; });
    o = await standing(15);
    check('and it is not there when the overlay comes back: what comes back is what still stands', back > 0 && kept && wrong === 0, [back > 0, kept, wrong]);
    check('with the reading of the screen as it is now: the button has its mark where it stands', !!o && o.marks.length === 15 && o.marks.every((m) => m.live) && !!by(o, A.showall, 'button') && !by(o, B.showall, 'button'), o && o.marks.length);
    await screen('b');
    await standing(15);

    /* ------------------------------------------------------------ a few pixels; one corner of the screen */
    console.log('\nA CARET, AND A CHANGE IN ONE CORNER');
    await screen('e');
    o = await standing(20);
    const nE = o ? o.marks.length : 0;
    const mName = o && by(o, E.name), mSave = o && by(o, E.save), mUnit = o && within(o, E.unit), mIcon = o && by(o, E.ic0), mLink = o && by(o, E.l1, 'link');
    check('the desk: a row of icons, two fields, a tick box, buttons, a dark panel - all boxed', nE >= 24 && !!mName && !!mSave && !!mUnit && !!mIcon && !!mLink, [nE, !!mName, !!mSave, !!mUnit, !!mIcon, !!mLink]);
    const bare = o ? o.marks.filter((m) => m.tag[2] === 0) : [];
    check('where things stand close together some go without their number - and are boxed all the same', bare.length > 0 && bare.length < nE / 2 && bare.every((m) => m.live && ringed(o, m)), [bare.length, nE]);
    check('every point that is named is still clear of every mark', !!o && o.marks.every((m) => !o.rects.some((r) => m.x >= r[0] - 2 && m.x < r[0] + r[2] + 2 && m.y >= r[1] - 2 && m.y < r[1] + r[3] + 2)));
    p = await over(`?at=${mUnit.tag[0]},${mUnit.tag[1]}`);
    check('on the dark panel a number has a white edge to it: it shows there as it does on white', same(p.other, WHITE), p.other);
    await over('?png=' + enc(L.path.join(L.WORK, 'overlay-desk.png')));
    let f0 = (await over()).frames; kept = true;
    await screen('g');                                                         // a caret in the first field
    await watch(1200, '?items=1', (w) => { if (!ringed(w, mName)) kept = false; });
    o = await standing(20);
    check('a caret in a field does not take its mark down', kept && !!o && !!by(o, E.name) && o.marks.length === nE, [kept, o && o.marks.length]);
    check('but the change is read all the same', !!o && o.frames > f0, [f0, o && o.frames]);
    await screen('e');
    o = await standing(20);
    t0 = Date.now(); gone = 0; kept = true;
    await screen('f');                                                         // one line of the dark panel reads otherwise, and there is one more button
    await watch(1500, '?items=1', (w, t) => {
      if (!gone && !ringed(w, mUnit)) gone = t;
      if (![mName, mSave, mIcon, mLink].every((m) => ringed(w, m))) kept = false;
    });
    check('a line that changes loses its mark at once', gone > 0 && gone - t0 <= 350, gone - t0);
    check('and no other mark on the screen so much as flickers', kept);
    o = await standing(20);
    const mUnitF = o && within(o, at.f.unit), mDel = o && by(o, at.f.delete, 'button');
    check('the line gets its mark back as it reads now, and the new button gets one', !!mUnitF && !same4(mUnitF.box, mUnit.box) && !!mDel && o.marks.length === nE + 1, [mUnitF && mUnitF.box, mUnit.box, !!mDel, o && o.marks.length]);

    /* ------------------------------------------------------------ a film */
    console.log('\nA FILM PLAYING');
    await screen('c');
    await c.sim(`/sim/page?png=${enc(png('c'))}&x=0&y=0&w=1280&h=720`);         // the same screen as a page, with a film playing in an empty part of it
    const FILM = [700, 300, 320, 200];
    await c.sim('/sim/page?film=' + FILM.join(','));
    o = await until((o) => o.up && o.going === 0 && o.marks.filter((m) => m.live).length >= 2 && o.marks.filter((m) => m.live).every((m) => m.y < 260), 9000, '?items=1');      // the three lines of this screen, and nothing of the last one
    const outside = o ? o.marks.filter((m) => m.live && !meet(boxOf(m), [FILM[0] - 8, FILM[1] - 8, FILM[2] + 16, FILM[3] + 16])) : [];
    f0 = o ? o.frames : 0; kept = outside.length >= 2; let onFilm = 0;
    await watch(3000, '?items=1', (w) => {
      if (!outside.every((m) => ringed(w, m))) kept = false;
      if (w.rects.some((r) => meet(r, FILM))) onFilm++;
    });
    o = await over();
    check('while a film plays the reader goes on reading', o.frames - f0 >= 3, [f0, o.frames]);
    check('nothing is ever drawn on the film: a reading of it is out of date before it can be', onFilm === 0, onFilm);
    check('and the marks on the rest of the screen stand through all of it', kept, outside.map((m) => m.text));
    s = await c.state();
    check('the overlay is still on', s.overlay.on === true && s.overlay.err === '', s.overlay);
    await c.sim('/sim/page?clear=1');

    /* ------------------------------------------------------------ it stands aside */
    console.log('\nIT STANDS ASIDE FOR A RECORDING AND FOR A RUN');
    await screen('a');
    o = await standing(15);
    await c.api('/api/rec?on=1&delay=0', null);
    s = await c.until((s) => s.mode === 'rec' && s.arm === 0 && (s.wheel.on || s.wheel.err), 9000);
    o = await until((o) => !o.up && o.patches === 0, 2000);
    check('a recording begins: the overlay comes down, every mark out of the camera’s picture', !!s && !!o, o);
    lbl = await says('#huOver', /ON · BACK WHEN THIS IS OVER/);
    check('the page says it will be back', /ON · BACK WHEN THIS IS OVER/.test(lbl), lbl);
    await sleep(300);
    await down(A.showall.x, A.showall.y);
    s = await c.until((s) => s.steps.length === 1 && s.steps[0].read, 20000);
    check('a click recorded then is read off a clean frame: WHAT is the button, by its words', !!s && !!s.steps[0].what && s.steps[0].what.text === 'Show all' && s.steps[0].what.type === 'button', s && s.steps[0].what);
    o = await over();
    check('nothing is on the screen while the recording is on', o.up === false && o.marks.length === 0);
    await key(VK.F5);
    s = await c.until((s) => s.mode === 'idle', 5000);
    o = await standing(15);
    check('the recording ends: the overlay is back, all fifteen', !!s && !!o && o.marks.length === 15);
    await c.sim('/sim/log?clear=1');
    await c.api('/api/play?on=1&delay=0', null);
    o = await until((o) => !o.up && o.patches === 0, 2000);
    check('a run begins: the overlay comes down again', !!o);
    s = await c.until((s) => s.mode === 'idle' && s.last && s.last.state === 'done', 30000);
    const log = await c.sim('/sim/log');
    const cl = log.find((e) => e.button === 'left');
    check('the run clicks its thing with nothing in the way', !!s && s.last.ok === true && !!cl && near(cl.x, A.showall.x) && near(cl.y, A.showall.y), [s && s.last, cl]);
    let early = 0;
    await watch(2500, '', (w) => { if (w.up) early++; });
    check('while the bar is still up to say how the run ended, the overlay waits', early === 0 && (await c.sim('/sim/bar')).up === true, early);
    o = await standing(15, 12000);
    check('and comes back once the bar has gone', !!o && (await c.sim('/sim/bar')).up === false);

    /* ------------------------------------------------------------ the size of the numbers */
    console.log('\nTHE SIZE OF THE PRINT, AND THE KIND OF WINDOW');
    await pg.click('#huOverMore');
    s = await c.until((s) => s.overlay.size === 1 && s.overlay.px === 13, 4000);
    o = await until((o) => o.up && o.going === 0 && o.marks.length === 15 && o.marks.every((m) => m.live && (m.tag[2] === 0 || m.tag[3] === 24)), 9000);
    check('+ on the page makes the print larger: digits 13 px tall, and every number is laid out afresh', !!s && !!o && /TYPE 13 PX/.test(await says('#huOverSize', /TYPE 13 PX/)), o && o.marks.map((m) => m.tag[3]));
    check('the browser keeps the size for the next time the program starts', await pg.evaluate(() => JSON.parse(localStorage.getItem('huella-overlay-2')).size) === 1);
    await pg.click('#huOverLess');
    o = await until((o) => o.up && o.going === 0 && o.marks.length === 15 && o.marks.every((m) => m.live && m.tag[3] === 17), 9000);
    check('− makes them smaller again', !!o);
    check('the window was made as the kind every click goes through', !!o && o.solid === false && o.kinds === 0, o && [o.solid, o.kinds]);
    await pg.click('#huOverThru');
    s = await c.until((s) => s.overlay.solid === true, 4000);
    o = await until((o) => o.solid === true && o.up && o.going === 0 && o.marks.length === 15 && o.marks.every((m) => m.live), 9000);
    check('CLICKS GO THROUGH, pressed, asks for the other kind - the one that is in every screenshot - with the same marks on it', !!s && !!o && o.kinds === 1 && /NO · IT IS IN EVERY SCREENSHOT/.test(await says('#huOverThru', /NO · IT IS IN EVERY SCREENSHOT/)) && await pg.locator('#huOverThru').getAttribute('aria-pressed') === 'false', o && [o.solid, o.kinds, o.marks.length]);
    check('the browser keeps that too', await pg.evaluate(() => JSON.parse(localStorage.getItem('huella-overlay-2')).solid) === true);
    await pg.click('#huOverThru');
    o = await until((o) => o.solid === false && o.up && o.going === 0 && o.marks.length === 15 && o.marks.every((m) => m.live), 9000);
    check('and pressed again, for the first kind once more', !!o && o.kinds === 2);


    /* ------------------------------------------------------------ what the software calls them */
    console.log('\nWHAT THE SOFTWARE CALLS THEM');
    const rc = (b, more) => Object.assign({ X: b.x0, Y: b.y0, W: b.x1 - b.x0, H: b.y1 - b.y0 }, more);
    const round = (b, w, h, more) => Object.assign({ X: b.x - (w >> 1), Y: b.y - (h >> 1), W: w, H: h }, more);
    const called = [                                                           // what "Windows" will say stands where, when it is asked
      rc(E.ic0, { Name: 'Select', Keys: 'S', Role: 43 }), rc(E.ic1, { Name: 'Rectangle', Role: 43 }),
      round(E.ic2, 60, 40, { Name: 'Tools', Role: 22 }),                       // a tool bar: a thing that holds things
      round(E.ic7, 30, 30, { Name: 'Play', Keys: 'Space', Role: 10 }),         // a button of a program's own making, no larger than it looks
      round(E.ic8, 90, 60, { Name: 'Canvas', Role: 10 }),                      // the same kind of thing, and much larger than the zone
      rc(E.ic9, { Name: 'Mail', Role: 43 }),
      rc(E.ic10, { Name: 'Card — “the long way round to the paper tray”', Role: 43 }),
      rc(E.ic11, { Name: 'Download', Keys: 'Ctrl+S', Role: 43 }),
      rc(E.tick, { Name: 'Remember me', Role: 44 }), rc(E.name, { Name: 'Name', Role: 42 }),
      { X: 0, Y: 0, W: 1280, H: 720, Name: 'Desk - the whole window', Role: 43 },
    ];
    const tell = (list) => fetch(c.base + '/sim/names', { method: 'POST', body: JSON.stringify(list) }).then((r) => r.json());
    const asked = async () => (await c.sim('/sim/names')).asks;
    const settled = (n, named, ms = 12000) => until((o) => o.up && o.going === 0 && !o.held && o.marks.length >= n && o.marks.every((m) => m.live) && o.marks.filter((m) => m.name).length === named, ms, '?items=1');
    const listUp = () => until((o) => o.up && o.going === 0 && o.marks.length === 15 && o.marks.every((m) => m.live), 9000);   // the list of jobs is on the screen, read and boxed: the desk has gone
    const numbered = (o) => o.marks.map((m) => m.x + ',' + m.y + (m.tag[2] > 0 ? ' #' : ' -')).sort().join('|');
    await tell(called);
    await c.sim('/sim/names?forget=1');                                        // the desk has been on the screen before, when nothing on it had a name
    const asks0 = await asked();
    await screen('e');
    o = await settled(20, 8);
    const mk = (id) => o && by(o, E[id]);
    zs = await zones();
    const mute = zs.filter((z) => !z.text && z.box[2] - z.box[0] >= 3 && z.box[3] - z.box[1] >= 3).length;
    check('a thing with no print of its own is given the name the software has for it', !!o && ['ic1', 'ic9', 'name', 'tick'].every(mk) && mk('ic1').name === 'Rectangle' && mk('ic9').name === 'Mail' && mk('name').name === 'Name' && mk('tick').name === 'Remember me', o && o.marks.map((m) => m.name));
    check('with the keys that work it, where the software says which', !!o && ['ic0', 'ic7', 'ic11'].every(mk) && mk('ic0').name === 'Select (S)' && mk('ic7').name === 'Play (Space)' && mk('ic11').name === 'Download (Ctrl+S)', o && ['ic0', 'ic7', 'ic11'].map((k) => mk(k) && mk(k).name));
    check('a long name is cut short, and what the type has no letter for is put plainly', !!o && !!mk('ic10') && mk('ic10').name === 'Card - "the long way round..', o && mk('ic10') && mk('ic10').name);
    check('the name of a thing that only holds others is not the zone’s name; nor is the name of one much larger than the zone', !!o && ['ic2', 'ic5', 'ic8'].every(mk) && ['ic2', 'ic5', 'ic8'].every((k) => mk(k).name === ''), o && ['ic2', 'ic5', 'ic8'].map((k) => mk(k) && mk(k).name));
    check('only what prints nothing of its own was asked after, each thing once', !!o && mute >= 9 && await asked() - asks0 === mute && o.marks.every((m) => !m.name || zs.some((z) => !z.text && near(z.x, m.x) && near(z.y, m.y))), [mute, await asked() - asks0]);
    check('the name stands after the number where there is room for both - and the number alone where there is not', !!o && o.marks.every((m) => m.tag[2] === 0 ? m.says === '' : m.says === m.text || (!!m.name && m.says === m.text + ' ' + m.name))
      && o.marks.filter((m) => m.name && m.says === m.text + ' ' + m.name).length >= 3 && o.marks.filter((m) => m.name && m.says === m.text).length >= 1, o && o.marks.map((m) => m.says));
    s = await c.state();
    lbl = await says('#huOverNames', /YES · WHAT THE SOFTWARE CALLS IT/); note = await says('#huOverNote', /8 of them have names the software gave/);
    check('the page says how many have a name', s.overlay.names === true && s.overlay.named === 8 && /YES · WHAT THE SOFTWARE CALLS IT/.test(lbl) && /8 of them have names the software gave\./.test(note), [lbl, note]);
    const withNames = numbered(o), plates = o.marks.filter((m) => m.tag[2] > 0).length;
    await pg.click('#huOverNames');
    s = await c.until((s) => s.overlay.names === false && s.overlay.named === 0, 4000);
    o = await until((o) => o.up && o.going === 0 && !o.held && o.marks.length >= 20 && o.marks.every((m) => m.live && m.name === '' && m.says === (m.tag[2] > 0 ? m.text : '')), 9000, '?items=1');
    check('NAMES, pressed, takes them off: every plate is its number and no more', !!s && !!o && /NO · NUMBERS ONLY/.test(await says('#huOverNames', /NO · NUMBERS ONLY/)) && await pg.locator('#huOverNames').getAttribute('aria-pressed') === 'false', o && o.marks.map((m) => m.says));
    check('no name cost any mark its number: the same marks are numbered with the names as without', !!o && plates >= 20 && numbered(o) === withNames, o && [numbered(o), withNames]);
    check('the browser keeps that for the next time the program starts', await pg.evaluate(() => JSON.parse(localStorage.getItem('huella-overlay-2')).names) === false);
    await c.sim('/sim/names?forget=1');                                        // as if the overlay had been switched on with NAMES at NO: nothing has been asked after
    await pg.click('#huOverNames');
    o = await settled(20, 8);
    check('pressed again, on a screen that does not change: the names are asked for there and then, and are back', !!o && await asked() - asks0 === 2 * mute && numbered(o) === withNames, [await asked() - asks0, mute]);
    await screen('a'); await listUp(); await screen('e');
    o = await settled(20, 8);
    check('and nothing that has been answered for is asked after twice', !!o && await asked() - asks0 === 2 * mute && numbered(o) === withNames, await asked() - asks0);

    await tell([]);                                                            // a program that does not yet say what its parts are called
    await c.sim('/sim/names?forget=1');
    const asks2 = await asked();
    await screen('a'); await listUp(); await screen('e');
    o = await settled(20, 0);
    for (const end = Date.now() + 6000; await asked() - asks2 < mute && Date.now() < end;) await sleep(50);
    const t2 = Date.now();
    await tell(called);                                                        // and now it does
    await screen('a'); await listUp(); await screen('e');
    o = await settled(20, 0); await sleep(700);
    check('a thing that had no name is not asked after again the moment it is next read', !!o && await asked() - asks2 === mute && o.marks.every((m) => m.name === ''), [await asked() - asks2, mute, o && o.marks.filter((m) => m.name).length]);
    await sleep(Math.max(0, 10800 - (Date.now() - t2)));
    await screen('a'); await listUp(); await screen('e');
    o = await settled(20, 8);
    check('but it is when it is read a while later: a program slow to say what its parts are called gets its second chance', !!o && await asked() - asks2 === 2 * mute && numbered(o) === withNames, [await asked() - asks2, mute, o && o.marks.filter((m) => m.name).length]);

    await c.sim('/sim/names?fail=' + enc('Windows would not say'));            // a machine on which there is no asking
    await screen('h');                                                         // the same desk with its tools in another ink: none of them looks as it did
    o = await settled(20, 2);                                                  // the field and the tick box look as they did, and keep their names
    s = await c.until((s) => s.overlay.nameless === 'Windows would not say', 6000);
    const inked = o ? numbered(o) : '';
    lbl = await says('#huOverNames', /YES · NONE TO BE HAD/); note = await says('#huOverNote', /There are no names to be had: Windows would not say\./);
    check('where Windows cannot be asked, the page says so, and why - and every number stands all the same', !!o && !!s && o.marks.filter((m) => m.tag[2] > 0).length >= 20 && /YES · NONE TO BE HAD/.test(lbl) && /There are no names to be had: Windows would not say\./.test(note), [!!o, !!s, lbl, note]);
    await c.sim('/sim/names?fail=&slow=250');                                  // and one on which every answer takes its time
    await screen('a'); await listUp();
    const asks1 = await asked();
    await screen('h');
    o = await settled(20, 2, 4000);
    const read0 = (await c.state()).overlay.frame, soon = await asked() - asks1;
    check('a reading is not kept waiting for its names: the numbers are up first', !!o && numbered(o) === inked && soon < mute - 2, [soon, o && o.marks.filter((m) => m.name).length]);
    o = await settled(20, 8, 15000);
    s = await c.state();
    check('and the same reading is laid out once more when they have come in: what could not be had before was asked after again', !!o && s.overlay.frame === read0 && s.overlay.nameless === '' && await asked() - asks1 === mute - 2 && numbered(o) === inked, [s.overlay.frame, read0, await asked() - asks1, mute, o && o.marks.filter((m) => m.name).length]);
    await c.sim('/sim/names?slow=0');

    /* ------------------------------------------------------------ the legend */
    console.log('\nTHE LEGEND');
    const table = (ms = 8000) => until((o) => o.up && o.going === 0 && !o.held && !!o.legend && o.legend.live && !o.peek && o.rects.some((r) => same4(r, o.legend.rect)), ms, '?items=1');
    const sameRows = (lg, o) => lg.rows.length + lg.more === o.marks.filter((m) => m.name).length && lg.rows.every((r) => o.marks.some((m) => m.name === r.name && m.x === r.x && m.y === r.y && m.type === r.type));
    await pg.click('#huOverKey');
    s = await c.until((s) => s.overlay.legend === 1 && s.overlay.table === 'up', 8000);
    o = await table();
    let lg = o && o.legend, R = lg ? lg.rect : [0, 0, 0, 0];
    check('LEGEND, pressed, puts up a table of every thing that has a name, each with the number that clicks it', !!s && !!lg && lg.rows.length === 8 && lg.more === 0 && sameRows(lg, o), lg);
    check('A to Z', !!lg && lg.rows.map((r) => r.name.toLowerCase()).every((n, i, a) => i === 0 || a[i - 1] <= n), lg && lg.rows.map((r) => r.name));
    zs = await zones();
    check('it stands where there is nothing: wholly on the screen, on no zone and on no mark', !!lg && R[0] >= 0 && R[1] >= 0 && R[0] + R[2] <= 1280 && R[1] + R[3] <= 719 && R[2] > 100 && R[3] > 100
      && zs.every((z) => !meet(R, [z.box[0], z.box[1], z.box[2] - z.box[0] + 1, z.box[3] - z.box[1] + 1])) && o.marks.every((m) => !meet(R, [m.box[0] - 4, m.box[1] - 4, m.box[2] - m.box[0] + 9, m.box[3] - m.box[1] + 9]) && (m.tag[2] === 0 || !meet(R, m.tag))), R);
    let px = await over(`?at=${R[0] + 2},${R[1] + 2}`), px2 = await over(`?at=${R[0]},${R[1]}`);
    check('another program’s picture has it - light ground, dark outline - and this program’s own frames have not', same(px.other, [0xF5, 0xF5, 0xF0]) && same(px2.other, [0x11, 0x11, 0x11]) && same(px.own, WHITE) && same(px2.own, WHITE), [px, px2]);
    await over('?png=' + enc(L.path.join(L.WORK, 'legend-1.png')));
    lbl = await says('#huOverKey', /A TO Z · UP/);
    check('the page says which order it is in, and that it is up', /LEGEND\s+A TO Z · UP/.test(lbl) && await pg.locator('#huOverKey').getAttribute('aria-pressed') === 'true', lbl);
    await pg.click('#huOverKey');
    s = await c.until((s) => s.overlay.legend === 2 && s.overlay.table === 'up', 8000);
    o = await until((o) => o.up && o.going === 0 && !!o.legend && o.legend.live && o.legend.rows.length === 8 && o.legend.rows[0].name === 'Select (S)' && o.rects.some((r) => same4(r, o.legend.rect)), 8000, '?items=1');
    lg = o && o.legend;
    const lines = lg ? lg.rows.map((r) => [r.y, r.x]) : [];
    check('pressed again: the same things in the order they stand on the screen, as a page is read', !!s && !!lg && sameRows(lg, o) && lines.every((v, i, a) => i === 0 || v[0] > a[i - 1][0] + 12 || (Math.abs(v[0] - a[i - 1][0]) <= 12 && v[1] > a[i - 1][1]))
      && /AS THEY STAND · UP/.test(await says('#huOverKey', /AS THEY STAND · UP/)), lg && lg.rows.map((r) => r.name + '@' + r.x + ',' + r.y));
    check('it has not moved: a table that jumps about cannot be read', !!lg && same4(lg.rect, R), lg && [lg.rect, R]);
    check('the browser keeps the choice', await pg.evaluate(() => JSON.parse(localStorage.getItem('huella-overlay-2')).legend) === 2);

    await c.sim('/sim/move?x=900&y=650');                                      // the pointer set down somewhere else: one move, not a mouse on the move
    o = await until((o) => o.peek === true && !o.rects.some((r) => same4(r, R)), 2000, '?items=1');
    s = await c.state();
    check('anything pressed, turned or moved, and it steps aside for a moment - the marks all stay', !!o && o.up && o.marks.length >= 20 && o.marks.every((m) => m.live) && o.rects.length > 40 && s.overlay.shut === false && s.overlay.table === 'aside', o && [o.peek, o.rects.length, s.overlay.table]);
    o = await table(4000);
    check('and is back where it was when nothing has come of it', !!o && same4(o.legend.rect, R) && (await c.state()).overlay.table === 'up', o && o.legend.rect);
    await screen('f');                                                         // one line of the dark panel changes, and a button more: none of it near the legend
    const calm = async (fn, ms = 9000) => { let o = await until(fn, ms, '?items=1'); if (o) { await sleep(400); o = await until(fn, 3000, '?items=1'); } return o; };   // as asked, and still so a moment later
    o = await calm((o) => o.up && o.going === 0 && !o.held && !!by(o, at.f.delete) && o.marks.every((m) => m.live) && !!o.legend && o.legend.live && o.legend.rows.length === 8 && o.rects.some((r) => same4(r, o.legend.rect)));
    check('the screen changes somewhere else: it is read again, and the legend stays where it stood', !!o && same4(o.legend.rect, R) && sameRows(o.legend, o), o && o.legend && o.legend.rect);
    const before = o ? o.marks.length : 0, seen0 = o ? o.frames : 0;
    await screen('i');                                                         // a line of print comes up in the empty corner - wholly under the legend
    await sleep(900);
    o = await over('?items=1');
    const T = I.toast, toast = [T.x0, T.y0, T.x1 - T.x0, T.y1 - T.y0];
    check('(the test’s line of print lies wholly under the legend)', toast[0] > R[0] + 6 && toast[1] > R[1] + 6 && toast[0] + toast[2] < R[0] + R[2] - 6 && toast[1] + toast[3] < R[1] + R[3] - 6, [toast, R]);
    check('what comes up wholly under the legend is not seen while nothing is touched: the legend is all any camera has of that part of the screen', !!o && o.marks.length === before && o.frames === seen0 && !within(o, T) && same4(o.legend.rect, R), o && [o.marks.length, before, o.frames, seen0]);
    await c.sim('/sim/move?x=905&y=655');
    o = await until((o) => o.up && o.going === 0 && !!within(o, T) && !!o.legend && o.legend.live && !o.peek && o.rects.some((r) => same4(r, o.legend.rect)), 9000, '?items=1');
    check('- and is seen, and boxed, the moment anything is: the legend finds itself another place', !!o && !meet(o.legend.rect, toast) && !same4(o.legend.rect, R) && sameRows(o.legend, o), o && o.legend && [o.legend.rect, toast]);
    check('through all of that the reader never read a line of it', await pg.evaluate(() => window.__own) === 0, await pg.evaluate(() => window.__own));

    await screen('e');
    o = await table(9000);
    const up = [];
    for (let k = 1; k <= 5; k++) {                                             // larger print, a size at a time: the table needs more room than there is
      await pg.click('#huOverMore');
      s = await c.until((s) => s.overlay.size === k && s.overlay.live >= 20 && (s.overlay.table === 'up' || s.overlay.table === 'no room'), 9000);
      await sleep(500);
      s = await c.state(); o = await over('?items=1');
      up.push(s.overlay.table === 'up' && !!o.legend ? { rows: o.legend.rows.length, more: o.legend.more, ok: sameRows(o.legend, o) && o.legend.rect[0] >= 0 && o.legend.rect[0] + o.legend.rect[2] <= 1280 && o.legend.rect[1] + o.legend.rect[3] <= 719 } : { none: s.overlay.table });
    }
    check('with larger print it lists what it has room for, and says how many more there are', up.every((u) => u.none === 'no room' || (u.ok && u.rows >= 3)) && up.some((u) => u.more > 0 && u.rows + u.more === 8), up);
    lbl = await says('#huOverKey', /NO ROOM FOR IT/);
    check('and where there is room for none of it, the page says so: the marks stand without it', up[4].none === 'no room' && /AS THEY STAND · NO ROOM FOR IT/.test(lbl) && o.up && o.marks.every((m) => m.live) && o.legend === null, [up[4], lbl]);
    for (let k = 4; k >= 0; k--) { await pg.click('#huOverLess'); await c.until((s) => s.overlay.size === k, 4000); }
    o = await table(9000);
    await pg.click('#huOverNames');
    s = await c.until((s) => s.overlay.names === false && s.overlay.table !== 'up', 5000);
    o = await until((o) => o.up && o.going === 0 && o.legend === null && o.marks.length >= 20 && o.marks.every((m) => m.live), 6000, '?items=1');
    check('a legend with no names to list is not put up: the page says it wants them', !!s && !!o && /AS THEY STAND · WANTS NAMES/.test(await says('#huOverKey', /WANTS NAMES/)), s && s.overlay.table);
    await pg.click('#huOverNames');
    o = await table(9000);
    await pg.click('#huOverKey');
    s = await c.until((s) => s.overlay.legend === 0 && s.overlay.table === '', 4000);
    o = await until((o) => o.up && o.going === 0 && o.legend === null && o.marks.length >= 20 && o.marks.every((m) => m.live), 6000, '?items=1');
    px = await over(`?at=${R[0] + 2},${R[1] + 2}`);
    check('pressed a third time, it is off: gone from the screen, the marks as they were', !!s && !!o && same(px.other, WHITE) && /LEGEND\s+OFF$/.test(await says('#huOverKey', /LEGEND\s+OFF$/)) && numbered(o) === withNames, [px, o && numbered(o) === withNames]);
    await tell([]);
    await screen('a');
    o = await standing(15);

    /* ------------------------------------------------------------ the pointer, walked over what has no name */
    console.log('\nTHE POINTER, WALKED OVER WHAT HAS NO NAME');
    // The stand-in's labels are small pictures of print, drawn by the browser as a label is: one comes up by the pointer
    // when the pointer has rested on its thing for half a second, and the thing lights up under it.
    const tipOf = async (name, lines) => {
      const cx = await br.newContext({ viewport: { width: 500, height: 80 }, deviceScaleFactor: 1 }), p_ = await cx.newPage();
      await p_.setContent(`<!doctype html><meta charset="utf-8"><body style="margin:0;background:#fff"><div id="tip" style="display:inline-block;white-space:nowrap;font:12px 'Segoe UI',Arial,Helvetica,sans-serif;color:#1a1a1a;background:#fff;border:1px solid #767676;padding:5px 8px;line-height:17px">${lines.join('<br>')}</div>`);
      const f = L.path.join(L.WORK, 'screens', 'tip-' + name + '.png');
      await p_.locator('#tip').screenshot({ path: f });
      await cx.close();
      return f;
    };
    const T_ = {};
    for (const [k, lines] of Object.entries({ select: ['Select tool'], rect: ['Rectangle (R)'], tri: ['Triangle'], menu: ['Menu'], play: ['Play (Space)', 'Start the simulation'], search: ['Looks for a part by its number'],
      card: ['Card reader'], down: ['Download (Ctrl+S)'], alpha: ['Alpha valve'], bravo: ['Bravo valve'], charlie: ['Charlie valve'], ash: ['Ash grey'] })) T_[k] = await tipOf(k, lines);
    // on the row of tools: six with a label, one with a label of two lines, one that says what it is at the foot of the window instead, one slow to say it - and one that says nothing
    const labels = (P) => [rc(P.ic0, { Png: T_.select }), rc(P.ic1, { Png: T_.rect }), rc(P.ic2, { Png: T_.tri }), rc(P.ic5, { Png: T_.menu }), rc(P.ic7, { Png: T_.play }),
      rc(P.ic8, { Png: T_.search, At: [60, 690] }), rc(P.ic10, { Png: T_.card, Delay: 1400 }), rc(P.ic11, { Png: T_.down })];
    const tips = (list) => fetch(c.base + '/sim/tips', { method: 'POST', body: JSON.stringify(list) }).then((r) => r.json());
    const WANT = { ic0: 'Select tool', ic1: 'Rectangle (R)', ic2: 'Triangle', ic5: 'Menu', ic7: 'Play (Space) - Start the simulation', ic8: 'Looks for a part by its number', ic10: 'Card reader', ic11: 'Download (Ctrl+S)' };
    const MUTE = ['ic0', 'ic1', 'ic2', 'ic5', 'ic7', 'ic8', 'ic9', 'ic10', 'ic11', 'tick'];   // what on the desk prints nothing and is about the size of a button
    const walked = () => c.sim('/sim/walk');
    const same2 = (a, b) => !!a && !!b && a[0] === b[0] && a[1] === b[1];
    const hov = () => pg.locator('#huOverHover').innerText();
    await tell([]);
    await c.sim('/sim/names?forget=1');
    await tips(labels(E));
    await screen('e');
    o = await settled(20, 0);
    for (const end = Date.now() + 6000; await asked() < mute && Date.now() < end;) await sleep(50);
    await c.sim('/sim/walk?clear=1'); await c.sim('/sim/log?clear=1');
    await sleep(3600);
    s = await c.state();
    let wk = await walked();
    check('HOVER starts switched off: with things on the screen that have no name, and nobody at the mouse, the pointer stays where it is', s.overlay.hover === false && s.overlay.walk === '' && wk.walk.length === 0 && /HOVER\s+OFF$/.test(await hov()), [s.overlay.hover, wk.walk.length, await hov()]);
    await c.sim('/sim/move?x=640&y=600');                                      // a hand puts the mouse down there, and lets go
    const let0 = (await walked()).now;
    await pg.click('#huOverHover');
    lbl = await says('#huOverHover', /WAITING FOR HANDS OFF/);
    s = await c.until((s) => s.overlay.walk === 'go', 9000, 40);
    const reads0 = await pg.evaluate(() => window.HUELLA.read());                // how many pictures the page has read whole, and how many it has only looked at for what had changed
    o = await until((o) => o.up === false && o.patches === 0, 3000);
    const lbl2 = await says('#huOverHover', /ON · AT \d+ OF 10/);
    check('switched on, it waits for the hands to have been off the mouse and the keys a while', /HOVER\s+ON · WAITING FOR HANDS OFF/.test(lbl) && !!s && await pg.locator('#huOverHover').getAttribute('aria-pressed') === 'true', lbl);
    check('then a round begins: every mark is kept, and none is on the screen - nothing is to be in a label’s way', !!s && s.overlay.walkOf === 10 && !!o && o.marks.length >= 20 && /ON · AT \d+ OF 10/.test(lbl2), [s && s.overlay.walkOf, !!o, lbl2]);
    let reads1 = reads0;
    for (const end = Date.now() + 70000; Date.now() < end; await sleep(40)) { if ((await c.state()).overlay.walk !== 'go') break; reads1 = await pg.evaluate(() => window.HUELLA.read()); }
    s = await c.until((s) => s.overlay.walk === 'spent', 70000, 100);
    o = await settled(20, 8);
    wk = await walked();
    const stops = wk.walk.slice(0, -1), rests = stops.filter((e, i) => i % 2 === 1), want10 = o ? MUTE.map((k) => mk(k) && mk(k).x + ',' + mk(k).y).sort().join(' ') : '';
    check('the pointer was rested on each thing that prints nothing and had no name - set down beside it first, then on it - and on nothing else', !!s && !!o && stops.length === 20 && rests.map((e) => e.x + ',' + e.y).sort().join(' ') === want10
      && rests.every((e, i) => stops[2 * i].x === e.x + 3 && stops[2 * i].y === e.y + 2) && wk.walk[0].t - let0 >= 2300, [stops.length, rests.map((e) => e.x + ',' + e.y).join(' '), want10, wk.walk.length && wk.walk[0].t - let0]);
    check('only the pointer moved: nothing was pressed, typed or turned', (await c.sim('/sim/log')).length === 0, await c.sim('/sim/log'));
    const refused0 = (await c.state()).refused;
    await c.sim('/sim/try');                                                   // the hands are told to click, to press a button, to press a key and to turn the wheel - with no run on, and by nobody the program knows
    check('outside a run the hands cannot press, type or turn, whoever tells them to: told four times, they refuse four times', (await c.sim('/sim/log')).length === 0 && (await c.state()).refused === refused0 + 4, [(await c.sim('/sim/log')).length, (await c.state()).refused - refused0]);
    check('while the round was on no picture was read whole: each was held against the one the round began with, and only what had changed was read', reads1.n - reads0.n <= 1 && reads1.q - reads0.q >= 10, [reads1.n - reads0.n, reads1.q - reads0.q]);
    const dwell = (k) => { const m = mk(k), i = rests.findIndex((e) => !!m && e.x === m.x && e.y === m.y); return i < 0 ? -1 : wk.walk[2 * i + 2].t - wk.walk[2 * i + 1].t; };   // how long the pointer rested on a thing
    const brisk = ['ic0', 'ic1', 'ic2', 'ic5', 'ic7', 'ic8', 'ic11'].map(dwell);
    check('a label is taken the moment it has stopped changing: where it took half a second to come, the pointer is on its way well inside a second', brisk.every((d) => d > 500 && d < 1050), brisk);
    check('a thing that shows nothing is given up sooner once the labels here have been seen to come - and a label slow to come is still waited for', dwell('ic9') >= 1750 && dwell('ic9') < 2400 && dwell('ic10') > 1400, [dwell('ic9'), dwell('ic10'), dwell('tick')]);
    check('what came up by the pointer is the thing’s name from then on - a short word and a slow label among them', !!o && ['ic0', 'ic1', 'ic2', 'ic5', 'ic10', 'ic11'].every((k) => mk(k) && mk(k).name === WANT[k]), o && ['ic0', 'ic1', 'ic2', 'ic5', 'ic10', 'ic11'].map((k) => mk(k) && mk(k).name));
    check('a second line of a label goes with the first: what the thing is called, and what it does', !!o && !!mk('ic7') && mk('ic7').name === WANT.ic7, o && mk('ic7') && mk('ic7').name);
    check('where nothing comes up by the pointer, one line posted elsewhere in the window is taken', !!o && !!mk('ic8') && mk('ic8').name === WANT.ic8, o && mk('ic8') && mk('ic8').name);
    check('a thing that shows nothing keeps its number and gets no name', !!o && !!mk('ic9') && !!mk('tick') && mk('ic9').name === '' && mk('tick').name === '' && mk('ic9').tag[2] > 0, o && [mk('ic9'), mk('tick')].map((m) => m && m.name));
    check('the pointer is put back where it was found', same2(wk.ptr, [640, 600]) && wk.walk.length === 21 && wk.walk[20].x === 640 && wk.walk[20].y === 600, wk.ptr);
    check('the marks are back on the screen, each name on its plate where there is room for it - a long one cut short there', !!o && o.up && mk('ic10').says === mk('ic10').text + ' Card reader'
      && o.marks.every((m) => m.tag[2] === 0 ? m.says === '' : m.says === m.text || m.says === m.text + ' ' + (m.name.length > 28 ? m.name.slice(0, 26).trim() + '..' : m.name)), o && o.marks.filter((m) => m.name).map((m) => m.says));
    await pg.click('#huOverKey');
    o = await table();
    check('and whole in the legend, each with the number that clicks it', !!o && o.legend.rows.length === 8 && Object.keys(WANT).every((k) => o.legend.rows.some((r) => r.name === WANT[k] && r.x === mk(k).x && r.y === mk(k).y)), o && o.legend.rows.map((r) => r.name));
    await over('?png=' + enc(L.path.join(L.WORK, 'hover-desk.png')));
    await pg.click('#huOverKey'); await c.until((s) => s.overlay.legend === 2, 3000); await pg.click('#huOverKey'); await c.until((s) => s.overlay.legend === 0, 3000);
    lbl = await says('#huOverHover', /NOTHING LEFT TO TRY/); note = await says('#huOverNote', /the pointer has read 8 names that way/);
    check('the page says how many names were read that way, and that nothing is left to try', /ON · NOTHING LEFT TO TRY/.test(lbl) && /8 of them have names - given by the software, or read off what came up under the pointer\. Since the program started the pointer has read 8 names that way\./.test(note), [lbl, note]);
    check('the browser does not keep this switch: it is never on of itself', await pg.evaluate(() => !('hover' in JSON.parse(localStorage.getItem('huella-overlay-2')))));
    await c.sim('/sim/walk?clear=1');
    await sleep(7000);
    check('nothing is rested on twice', (await walked()).walk.length === 0 && (await c.state()).overlay.walk === 'spent', (await walked()).walk.length);

    const H = at.h;                                                            // the desk in another ink: the same things, none of them seen before
    await c.sim('/sim/names?forget=1');
    await screen('a'); await listUp(); await screen('h');
    s = await c.until((s) => s.overlay.walk === 'go' && s.overlay.walkAt >= 2, 40000, 40);
    const been = s ? s.overlay.walkAt : 0;
    await c.sim('/sim/move?x=700&y=500');                                      // a hand takes the mouse
    const took = (await walked()).walk.length;
    await sleep(700);
    wk = await walked(); s = await c.state(); o = await until((o) => o.up === true, 3000);
    check('a hand that takes the mouse stops it there and then: the mouse is the hand’s, and the marks are back', wk.walk.length === took && same2(wk.ptr, [700, 500]) && s.overlay.walk === 'hand' && !!o, [wk.walk.length, took, wk.ptr, s.overlay.walk]);
    s = await c.until((s) => s.overlay.walk === 'go', 12000, 40);
    check('with the hands off again a while it goes on, with the things it had not been to', !!s && s.overlay.walkOf <= 10 - been && s.overlay.walkOf >= 9 - been, s && [s.overlay.walkOf, been]);
    await c.until((s) => s.overlay.walk === 'go' && s.overlay.walkAt >= 1, 30000, 40);
    await c.sim('/sim/down?vk=65&ms=60');                                      // a key is pressed
    const typed = (await walked()).walk.length;
    await sleep(700);
    wk = await walked(); s = await c.state();
    check('a key pressed stops it as well', wk.walk.length === typed && s.overlay.walk === 'hand', [wk.walk.length, typed, s.overlay.walk]);
    await c.sim('/sim/move?x=640&y=600');
    await sleep(300);
    await c.sim('/sim/walk?clear=1');
    const held0 = Date.now();
    await c.sim('/sim/down?vk=1&ms=6000');                                     // a button of the mouse goes down and is held there, the mouse at rest: a finger on the arrow of a scroll bar
    let went = false;
    while (Date.now() - held0 < 5700) { if ((await c.state()).overlay.walk === 'go') went = true; await sleep(60); }
    const heldMoves = (await walked()).walk.length;
    s = await c.until((s) => s.overlay.walk === 'go', 9000, 40);
    const began = Date.now() - held0;
    check('a button of the mouse held down is a hand at the mouse for as long as it is held, though nothing moves: the pointer is let be until it has been let go a while', !went && heldMoves === 0 && !!s && began >= 8300, [went, heldMoves, began]);
    await c.until((s) => s.overlay.walk === 'go' && s.overlay.walkAt >= 1, 30000, 20);   // one thing done: the pointer is about to be moved on
    for (const n = (await walked()).walk.length, end = Date.now() + 4500; (await walked()).walk.length === n && Date.now() < end;) await sleep(5);
    await c.sim('/sim/down?vk=1&ms=30');                                       // a click with the mouse not moved - a tap on a touchpad - at the very moment the pointer is being moved
    const tapped = await walked();
    await sleep(700);
    wk = await walked(); s = await c.state();
    check('a click made without moving the mouse stops it too, whenever it comes - also at the very moment the pointer is being moved', wk.walk.length <= tapped.walk.length + 1 && s.overlay.walk === 'hand'
      && Math.abs(wk.ptr[0] - tapped.ptr[0]) <= 3 && Math.abs(wk.ptr[1] - tapped.ptr[1]) <= 3, [wk.walk.length - tapped.walk.length, s.overlay.walk, tapped.ptr, wk.ptr]);
    await c.sim('/sim/move?x=640&y=600');
    s = await c.until((s) => s.overlay.walk === 'spent', 90000, 100);
    o = await settled(20, 8);
    check('and in the end each of them has the name that came up for it', !!s && !!o && Object.keys(WANT).every((k) => by(o, H[k]) && by(o, H[k]).name === WANT[k]) && same2((await walked()).ptr, [640, 600]), o && Object.keys(WANT).map((k) => by(o, H[k]) && by(o, H[k]).name));

    const J = at.j;                                                            // a third ink, and a second row of the same tools: nineteen things without a name
    await tips(labels(J).concat([rc(J.ic12, { Png: T_.alpha, Linger: 800 }), rc(J.ic13, { Png: T_.bravo, Linger: 800 }), rc(J.ic14, { Png: T_.charlie, Linger: 800 })]));   // three in a row whose labels are slow to go
    await c.sim('/sim/names?forget=1');
    await screen('a'); await listUp(); await screen('j');
    await c.until((s) => s.overlay.boxes >= 30 && s.overlay.walk !== 'spent', 15000, 40);
    const rounds = [];                                                         // each round: how many things, when it began and ended, and whether the marks were on the screen after it
    for (let end = Date.now() + 150000, was = '', shown = false; Date.now() < end; await sleep(60)) {
      const q = await c.state(), w = q.overlay.walk;
      if (w === 'go' && was !== 'go') rounds.push({ from: Date.now(), of: q.overlay.walkOf });
      if (w !== 'go' && was === 'go') { rounds[rounds.length - 1].to = Date.now(); shown = false; }
      if (w !== 'go' && rounds.length && !shown && (await over()).up) { rounds[rounds.length - 1].shown = true; shown = true; }
      was = w;
      if (w === 'spent' && rounds.length) break;
    }
    o = await settled(30, 11, 15000);
    if (!o) { const q = await over(); console.log('   not as expected:', JSON.stringify({ up: q.up, going: q.going, held: q.held, marks: q.marks.length, live: q.marks.filter((m) => m.live).length, names: q.marks.filter((m) => m.name).map((m) => m.x + ',' + m.y + ' ' + m.name) }), JSON.stringify(rounds), JSON.stringify((await c.state()).overlay.walk)); }
    const gaps = rounds.slice(1).map((r, i) => r.from - rounds[i].to);
    check('where there are more than sixteen it goes round sixteen at a time', rounds.length === 2 && rounds[0].of === 16 && rounds[1].of >= 1 && rounds[1].of <= 4, rounds.map((r) => r.of));
    check('between two rounds the marks are on the screen a while, with what has been learnt so far', rounds.length === 2 && rounds[0].shown === true && gaps[0] >= 1400, [rounds.map((r) => r.of), gaps]);
    check('a label slow to go is not taken for the next thing’s: each of three in a row has its own', !!o && by(o, J.ic12).name === 'Alpha valve' && by(o, J.ic13).name === 'Bravo valve' && by(o, J.ic14).name === 'Charlie valve'
      && Object.keys(WANT).every((k) => by(o, J[k]) && by(o, J[k]).name === WANT[k]), o && ['ic12', 'ic13', 'ic14'].concat(Object.keys(WANT)).map((k) => by(o, J[k]) && by(o, J[k]).name));

    check('a thing that looks the same as one that showed nothing is passed over - and one that looks the same as a thing whose label came up is not', (await c.state()).overlay.alike === 1, (await c.state()).overlay.alike);

    await c.sim('/sim/walk?clear=1');
    await screen('n');                                                         // the same screen, but for a blot on one of the things that showed nothing: by its pixels another thing, in the same place
    let again = false;
    for (const end = Date.now() + 7000; Date.now() < end; await sleep(80)) if ((await c.state()).overlay.walk === 'go') again = true;
    wk = await walked();
    check('a place where a thing showed nothing stays shut, whatever stands in it comes to look like: the pointer is not sent back to it', !again && wk.walk.length === 0 && (await c.state()).overlay.walk === 'spent', [again, wk.walk.length, (await c.state()).overlay.walk]);
    const quiet = async (ms) => { let went = false; for (const end = Date.now() + ms; Date.now() < end; await sleep(80)) if ((await c.state()).overlay.walk === 'go') went = true; return went; };
    const restsOn = (w, m) => !m ? -1 : w.walk.filter((e) => e.x === m.x && e.y === m.y).length;
    await screen('p');                                                         // now a speck on a thing that has a name: by its pixels a thing never seen, and unnamed
    again = await quiet(6000);
    o = await settled(30, 11, 9000);
    check('a name read under the pointer stays with its place while nothing is pressed: the thing there differs by a hair, and it is that thing still - named, and not gone back to', !again && (await walked()).walk.length === 0 && !!o && !!by(o, J.ic1) && by(o, J.ic1).name === 'Rectangle (R)',
      [again, (await walked()).walk.length, o && by(o, J.ic1) && by(o, J.ic1).name]);
    await screen('q');                                                         // a blot on it: no longer the same thing to look at
    again = await quiet(6000);
    o = await settled(30, 10, 9000);
    check('where the thing in a place has changed out of knowing its name is not carried over - and still the pointer does not go back to it: nothing has been pressed', !again && (await walked()).walk.length === 0 && !!o && !!by(o, J.ic1) && by(o, J.ic1).name === '',
      [again, (await walked()).walk.length, o && by(o, J.ic1) && by(o, J.ic1).name]);
    await c.sim('/sim/move?x=700&y=500');                                      // a hand moves the mouse and lets go: a mouse moved puts no other thing in a place
    again = await quiet(6500);
    check('a mouse moved is nothing pressed: the place stays shut', !again && (await walked()).walk.length === 0 && (await c.state()).overlay.walk === 'spent', [again, (await walked()).walk.length, (await c.state()).overlay.walk]);
    await key(65);                                                             // a key is pressed: that may have put another thing there
    s = await c.until((s) => s.overlay.walk === 'go', 12000, 40);
    const opened = s ? s.overlay.walkOf : 0;
    s = await c.until((s) => s.overlay.walk === 'spent', 20000, 100);
    o = await settled(30, 11, 9000);
    wk = await walked();
    check('once something has been pressed the place is open again: the thing that changed is gone to - that one, once - and has its name', opened === 1 && !!s && !!o && !!by(o, J.ic1) && by(o, J.ic1).name === 'Rectangle (R)' && restsOn(wk, by(o, J.ic1)) === 1,
      [opened, o && by(o, J.ic1) && by(o, J.ic1).name, o && restsOn(wk, by(o, J.ic1))]);
    await c.sim('/sim/walk?clear=1');
    await screen('n');                                                         // the blot on the thing that showed nothing again: and a key has been pressed since the pointer rested there
    s = await c.until((s) => s.overlay.walk === 'go', 12000, 40);
    const opened2 = s ? s.overlay.walkOf : 0;
    s = await c.until((s) => s.overlay.walk === 'spent', 20000, 100);
    wk = await walked();
    again = await quiet(5000);
    check('so with a place where nothing came up: what stands there now is tried, once - and then that place is done with again', opened2 === 1 && !!s && wk.walk.filter((e) => e.x === J.ic17.x && Math.abs(e.y - J.ic17.y) <= 2 || Math.abs(e.x - J.ic17.x) <= 12 && Math.abs(e.y - J.ic17.y) <= 12).length >= 2
      && !again && (await walked()).walk.length === wk.walk.length, [opened2, wk.walk.length, again]);
    await pg.click('#huOverHover');
    await c.until((s) => s.overlay.hover === false, 3000, 40);
    await pg.click('#huOverHover');                                            // off, and on again: that is how to have the screen gone round afresh
    s = await c.until((s) => s.overlay.walk === 'go', 30000, 40);
    check('switched off and on again, it goes round afresh: what showed nothing is tried once more', !!s && s.overlay.walkOf >= 5, s && s.overlay.walkOf);
    await c.sim('/sim/move?x=640&y=600');                                      // a hand, to stop that round
    await c.until((s) => s.overlay.walk !== 'go', 3000, 40);

    const M = at.m;                                                            // a fifth ink, and under the tools a row of six empty squares, each the same as the next
    const homeM = [M.ic0.x0 + 3, M.ic0.y0 + 3];                                // and this time the hand leaves the pointer lying on a thing
    await tips(labels(M).concat([rc(M.bl6, { Png: T_.ash })]));           // the seventh square has a label
    await c.sim('/sim/names?forget=1');
    await screen('a'); await listUp();
    await c.sim('/sim/move?x=' + homeM[0] + '&y=' + homeM[1]);
    await screen('m');
    await c.sim('/sim/walk?clear=1');
    await c.until((s) => s.overlay.walk === 'go', 30000, 40);
    s = await c.until((s) => s.overlay.walk === 'spent', 90000, 100);
    wk = await walked();
    await sleep(6000);                                                         // the pointer lies where it was found again: on a thing, which is lit under it
    const stayed = await walked(), stayedAs = (await c.state()).overlay.walk;
    await c.sim('/sim/move?x=640&y=600');                                      // and now the hand takes it off that thing
    o = await settled(27, 9, 15000);
    const blanks = o ? ['bl0', 'bl1', 'bl2', 'bl3', 'bl4', 'bl5'].map((k) => by(o, M[k])) : [], beenOn = (m) => !m ? -1 : wk.walk.filter((e) => e.x === m.x && e.y === m.y).length;
    note = await says('#huOverNote', /passed over/);
    check('of six empty squares that look the same the pointer rests on one: it shows nothing, and the other five are taken to show nothing', !!s && blanks.length === 6 && blanks.every((m) => !!m && m.name === '') && blanks.filter((m) => beenOn(m) === 1).length === 1
      && blanks.filter((m) => beenOn(m) === 0).length === 5 && s.overlay.alike === 5 && /5 things look the same as one that showed nothing, and are passed over\./.test(note), [blanks.map(beenOn), s && s.overlay.alike, note.slice(-120)]);
    check('a seventh square, all but the same - a shade darker - is not one of them: it is rested on, and has the name that came up for it', !!o && !!by(o, M.bl6) && by(o, M.bl6).name === 'Ash grey' && beenOn(by(o, M.bl6)) === 1, o && by(o, M.bl6) && [by(o, M.bl6).name, beenOn(by(o, M.bl6))]);
    check('between two rounds the pointer is only put out of the way; it is put back where it was found - on a thing, here - once, when there is nothing left to go round', wk.walk.length > 4 && !(wk.walk[0].x === homeM[0] && wk.walk[0].y === homeM[1])
      && wk.walk.filter((e) => e.x === homeM[0] && e.y === homeM[1]).length === 1 && wk.walk[wk.walk.length - 1].x === homeM[0] && wk.walk[wk.walk.length - 1].y === homeM[1] && same2(wk.ptr, homeM), [wk.walk.filter((e) => e.x === homeM[0] && e.y === homeM[1]).length, wk.ptr, homeM]);
    check('and there it stays: a thing lit by the pointer lying on it is, by its pixels, a thing never seen - and the pointer is not sent off and put back for that, over and over', stayed.walk.length === wk.walk.length && same2(stayed.ptr, homeM) && stayedAs === 'spent',
      [stayed.walk.length - wk.walk.length, stayed.ptr, stayedAs]);
    check('and the things beside them that have labels have their names all the same', !!o && Object.keys(WANT).every((k) => by(o, M[k]) && by(o, M[k]).name === WANT[k]), o && Object.keys(WANT).map((k) => by(o, M[k]) && by(o, M[k]).name));

    await tips(labels(at.k));                                                  // a fourth ink
    await c.sim('/sim/names?forget=1');
    await screen('a'); await listUp(); await screen('k');
    await c.until((s) => s.overlay.walk === 'go' && s.overlay.walkAt >= 1, 30000, 40);
    await pg.click('#huOverHover');
    s = await c.until((s) => s.overlay.hover === false && s.overlay.walk === '', 3000, 40);
    let n0 = (await walked()).walk.length;
    await sleep(700);
    const left = (await walked()).ptr;                                         // the pointer lies on the thing it was at, with that thing's label up
    check('switched off in the middle of a round, it stops where it is', !!s && (await walked()).walk.length === n0 && /HOVER\s+OFF$/.test(await says('#huOverHover', /OFF$/)), [(await walked()).walk.length, n0]);
    await c.sim('/sim/walk?clear=1');
    await pg.click('#huOverHover');
    s = await c.until((s) => s.overlay.walk === 'go' && s.overlay.walkAt >= 1, 30000, 40);
    wk = await walked();
    check('switched on with the pointer lying on a thing, it first puts the pointer where there is nothing: a label that is up already could not be seen to come up', !!s && wk.walk.length >= 3 && !same2([wk.walk[0].x, wk.walk[0].y], left)
      && o.marks.every((m) => !(wk.walk[0].x >= m.box[0] - 12 && wk.walk[0].x <= m.box[2] + 12 && wk.walk[0].y >= m.box[1] - 12 && wk.walk[0].y <= m.box[3] + 12)) && wk.walk[1].t - wk.walk[0].t >= 550, [left, wk.walk.slice(0, 2)]);
    await c.api('/api/rec?on=1&delay=0', null);
    s = await c.until((s) => s.mode === 'rec', 3000, 40);
    n0 = (await walked()).walk.length;
    await sleep(700);
    check('a recording begins: the pointer is let be, and the page says the walking will be back', !!s && (await walked()).walk.length === n0 && /ON · BACK WHEN THIS IS OVER/.test(await says('#huOverHover', /BACK WHEN/)), [(await walked()).walk.length, n0]);
    await key(VK.F5);
    await c.until((s) => s.mode === 'idle', 5000);
    await c.sim('/sim/move?x=640&y=600');
    s = await c.until((s) => s.overlay.walk === 'go' && s.overlay.walkAt >= 1, 30000, 40);
    const had = s ? s.overlay.learnt : -1;
    await screen('a');                                                         // the whole screen changes under the resting pointer
    s = await c.until((s) => s.overlay.walk !== 'go', 8000, 40);
    o = await listUp();
    wk = await walked();
    check('the screen changing under the resting pointer ends the round: the pointer goes back, and nothing on the new screen is taken for a name', !!s && !!o && had >= 0 && same2(wk.ptr, [640, 600]) && o.marks.every((m) => m.name === '') && (await c.state()).overlay.learnt <= had + 1, [wk.ptr, s && s.overlay.walk, had, (await c.state()).overlay.learnt]);
    await pg.click('#huOverNames');                                            // without NAMES there is nothing to walk for
    await c.until((s) => s.overlay.names === false, 3000);
    await c.sim('/sim/names?forget=1');
    await screen('k');
    await until((o) => o.up && o.going === 0 && o.marks.length >= 20 && o.marks.every((m) => m.live), 9000);
    await c.sim('/sim/walk?clear=1');
    await sleep(4500);
    check('with NAMES off it does not walk, and the page says what it wants', (await walked()).walk.length === 0 && /ON · WANTS NAMES/.test(await says('#huOverHover', /WANTS NAMES/)), (await walked()).walk.length);
    await pg.click('#huOverHover');
    await c.until((s) => s.overlay.hover === false, 3000);
    await pg.click('#huOverNames');
    await c.until((s) => s.overlay.names === true, 3000);
    check('through all of it nothing was pressed, typed or turned by the program, and the reader read none of the overlay', (await c.sim('/sim/log')).length === 0 && await pg.evaluate(() => window.__own) === 0, [await c.sim('/sim/log'), await pg.evaluate(() => window.__own)]);
    await tips([]);
    await screen('a');
    o = await standing(15);

    console.log('\nWHAT IS A NAME, AND WHAT IS A THING');
    // A label is words that come up when the pointer comes, and stay. A line of figures is a meter; a line at the foot of
    // the window that comes up late came by itself; print that is there in one picture and gone in the next is a flicker.
    for (const [k, lines] of Object.entries({ pct: ['2.5%'], cpu: ['CPU: 2.0%'], valve: ['Valve open'] })) T_[k] = await tipOf(k, lines);
    const Sx = at.s;
    await tips([rc(Sx.ic0, { Png: T_.pct }), rc(Sx.ic1, { Png: T_.cpu, At: [60, 690], Delay: 1400 }), rc(Sx.ic2, { Png: T_.valve, At: [60, 690] }), rc(Sx.ic5, { Png: T_.menu, Gone: 60 }), rc(Sx.ic7, { Png: T_.play })]);
    await c.sim('/sim/names?forget=1');
    await c.sim('/sim/move?x=640&y=600');
    await screen('s');
    await until((o) => o.up && o.going === 0 && o.marks.length >= 20 && o.marks.every((m) => m.live), 9000);
    await c.sim('/sim/walk?clear=1');
    await pg.click('#huOverHover');
    await c.until((s) => s.overlay.walk === 'go', 12000, 40);
    s = await c.until((s) => s.overlay.walk === 'spent', 90000, 100);
    o = await settled(20, 1, 9000);
    wk = await walked();
    const nm = (k) => o && by(o, Sx[k]) ? by(o, Sx[k]).name : null, on_ = (k) => o && by(o, Sx[k]) ? wk.walk.filter((e) => e.x === by(o, Sx[k]).x && e.y === by(o, Sx[k]).y).length : -1;
    check('a name is words: a line of figures that comes up by the pointer is a reading of something, and the thing stays without a name', !!s && nm('ic0') === '' && on_('ic0') === 1, [nm('ic0'), on_('ic0')]);
    check('a line at the foot of the window that comes up long after the pointer came, came by itself: it is no name - and print in that place is not taken for one again', nm('ic1') === '' && nm('ic2') === '' && on_('ic1') === 1 && on_('ic2') === 1, [nm('ic1'), nm('ic2')]);
    check('print that is there in one picture and gone in the next is a flicker, and no name', nm('ic5') === '' && on_('ic5') === 1, [nm('ic5'), on_('ic5')]);
    check('and a label that comes up and stays is a name as before', nm('ic7') === 'Play (Space) - Start the simulation' && (await c.state()).overlay.learnt >= 1, nm('ic7'));

    // A picture of the screen on the screen: a preview, a screen being shared. What stands in it looks like the things
    // it is a picture of - and HUELLA's own marks are in it, at half their size, whenever they are on the screen.
    const own0 = await pg.evaluate(() => window.__own);                        // the reader may well read the marks in a picture of them: that is not the overlay being read
    const RR = at.r, glass = [660, 640, 660 + 178, 640 + 46];
    await tips(labels(RR).concat([rc(RR.big0, { Png: T_.alpha }), rc(RR.big1, { Png: T_.bravo }), rc(RR.big2, { Png: T_.charlie }), rc(RR.big3, { Png: T_.card }), rc(RR.big4, { Png: T_.ash }), rc(RR.big5, { Png: T_.down })]));
    await c.sim('/sim/names?forget=1');
    await screen('a'); await listUp();
    await c.sim('/sim/move?x=1100&y=650');
    await c.sim('/sim/glass?from=606,520,356,92&to=660,640');
    await screen('r');
    await c.sim('/sim/walk?clear=1');
    await c.until((s) => s.overlay.walk === 'go', 30000, 40);
    s = await c.until((s) => s.overlay.walk === 'spent', 150000, 100);
    wk = await walked();
    const inGlass = (w) => w.walk.filter((e, i) => e.x >= glass[0] && e.x <= glass[2] && e.y >= glass[1] && e.y <= glass[3]);
    const shutPics = (await c.sim('/sim/hover')).spots.filter((p) => p.pic && p.hard && p.shut && p.x >= glass[0] && p.x <= glass[2] && p.y >= glass[1] && p.y <= glass[3]).length;
    o = await over('?items=1');
    note = await says('#huOverNote', /left alone/);
    const bigNames = ['big0', 'big1', 'big2', 'big3', 'big4', 'big5'].map((k) => o && by(o, RR[k]) ? by(o, RR[k]).name : null);
    check('the things themselves are gone round as ever, each with the name that came up for it', !!s && bigNames.join('|') === 'Alpha valve|Bravo valve|Charlie valve|Card reader|Ash grey|Download (Ctrl+S)', bigNames);
    check('a picture of the screen, on the screen, is told from the screen: its things stand to the real ones as smaller copies, all by one measure. Four of the six are rested on, last of all; they show nothing; the other two are left alone', !!s && inGlass(wk).length === 8
      && shutPics >= 6 && shutPics <= 8 && s.overlay.pics >= 6, [inGlass(wk).length, shutPics, s && s.overlay.pics]);   // six pictures; and now and then a place where one of HUELLA's own marks showed in the picture, and was read as a thing
    check('and the page says so', /[678] places hold pictures, not things - of this screen, or moving\. They are left alone\./.test(note), note.slice(-200));
    const before2 = inGlass(wk).length;
    await key(65);                                                             // something is pressed: every place the pointer has rested in is open again - but a picture is a picture
    again = await quiet(7000);
    wk = await walked();
    check('and it stays so when something is pressed: no picture is gone to a second time', inGlass(wk).length === before2 && (await c.state()).overlay.walk === 'spent', [inGlass(wk).length, before2, again]);
    check('through that, too, nothing was pressed, typed or turned by the program', (await c.sim('/sim/log')).length === 0, await c.sim('/sim/log'));
    await pg.click('#huOverHover');
    await c.until((s) => s.overlay.hover === false, 3000);
    await c.sim('/sim/glass');
    await tips([]);
    await screen('a');
    o = await standing(15);
    await pg.evaluate((n) => { window.__own = n; }, own0);

    /* ------------------------------------------------------------ switched off */
    console.log('\nSWITCHED OFF');
    await pg.click('#huOver');
    o = await until((o) => !o.up && o.patches === 0, 3000);
    s = await c.until((s) => s.overlay.on === false && s.camera === 'off', 3000);
    check('OVERLAY again switches it off: nothing on the screen, and the camera off', !!o && !!s && o.marks.length === 0, [o, s && s.camera]);
    lbl = await says('#huOver', /OVERLAY\s+OFF$/); note = await says('#huOverNote', /^$/);
    check('the page says OFF', /OVERLAY\s+OFF$/.test(lbl) && await pg.locator('#huOver').getAttribute('aria-pressed') === 'false' && note === '', [lbl, note]);
    check('in all of this the reader never once read one of the overlay’s own numbers', await pg.evaluate(() => window.__own) === 0, await pg.evaluate(() => window.__own));

    /* ------------------------------------------------------------ other machines */
    console.log('\nOTHER MACHINES');
    await over('?seen=0');                                                     // a camera that does not have the overlay in its pictures
    await pg.click('#huOver');
    o = await standing(15);
    s = await c.until((s) => s.overlay.seen === false, 5000);
    note = await says('#huOverNote', /does not have the overlay in its picture/);
    check('where the camera does not have the overlay in its picture, everything is as before - and it says so', !!o && !!s && /does not have the overlay in its picture/.test(note), [s && s.overlay.seen, note]);
    p = await over(`?at=${mShow.x},${mShow.box[1] - 2}`);
    check('another program’s picture has it in it all the same', same(p.other, GREEN) && same(p.own, WHITE), [p.other, p.own]);
    await pg.click('#huOver');
    await until((o) => !o.up && o.patches === 0, 3000);
    await over('?seen=1&lag=200');                                             // a screen slower to show a change than the camera allows for
    await pg.click('#huOver');
    o = await standing(15);
    await screen('b'); await sleep(300); o = await standing(15);
    await screen('a'); await sleep(300); o = await standing(15);
    await screen('e'); await sleep(300); o = await standing(20);
    await screen('a'); await sleep(300); o = await standing(15);
    s = await c.state();
    check('on a screen slow to show a change, a mark is waited out of the picture: the reader still never reads one', !!o && s.overlay.on === true && s.overlay.err === '' && await pg.evaluate(() => window.__own) === 0, [s.overlay, await pg.evaluate(() => window.__own)]);
    await over('?lag=600');                                                    // slower still: for over half a second a mark told to go is in the camera's picture yet, and no picture is fit to be a frame
    await sleep(800);
    o = await standing(15);
    const fr0 = o ? o.frames : -1, rd0 = (await c.state()).overlay.frame;
    await screen('e'); await sleep(280);                                       // the screen changes - and is back as it was before a frame could be made of the change
    const mid = await over();
    await screen('a');
    o = await until((o) => o.up && o.going === 0 && o.marks.length === 15 && o.marks.every((m) => m.live), 6000);
    s = await c.state();
    check('a screen that changes and goes back to what was read, with no frame to show for it, has its marks back all the same', !!o && mid.marks.length === 15 && mid.marks.filter((m) => !m.live).length >= 10 && o.frames === fr0 && s.overlay.frame === rd0 && await pg.evaluate(() => window.__own) === 0,
      [mid.marks.filter((m) => !m.live).length, o && o.frames, fr0, s.overlay.frame, rd0]);
    await over('?lag=30');
    await sleep(400);
    await over('?stuck=1');                                                    // a screen that keeps the overlay it has, whatever is asked next
    await pg.click('#huOverMore');                                             // every number is to be drawn afresh, larger: the old ones stay
    s = await c.until((s) => s.overlay.on === false && /would not leave the screen/.test(s.overlay.quit), 20000);
    check('where the camera cannot be kept from the overlay, the overlay switches itself off rather than box its own boxes', !!s, (await c.state()).overlay);
    await sleep(300);
    lbl = await says('#huOver', /OVERLAY\s+OFF · SWITCHED ITSELF OFF/); note = await says('#huOverNote', /The overlay switched itself off: marks it had taken down would not leave the screen/);
    check('and the page says so, and why', /OVERLAY\s+OFF · SWITCHED ITSELF OFF/.test(lbl) && /The overlay switched itself off: marks it had taken down would not leave the screen: this program.s camera could not be kept from them\./.test(note), [lbl, note]);
    await over('?stuck=0');
    await pg.click('#huOverLess');
    await sleep(300);
    await over('?fail=' + enc('no window to be had'));                         // a machine on which its window cannot be made
    await pg.click('#huOver');
    s = await c.until((s) => s.overlay.on === true && s.overlay.err === 'no window to be had', 5000);
    await sleep(300);
    lbl = await says('#huOver', /ON · NOT ON THE SCREEN/); note = await says('#huOverNote', /could not be put on the screen: no window to be had/);
    check('where its window cannot be made, it says that, and why', !!s && /ON · NOT ON THE SCREEN/.test(lbl) && /could not be put on the screen: no window to be had/.test(note), [s && s.overlay.err, lbl, note]);
    await pg.click('#huOver');
    await over('?fail=');
    s = await c.until((s) => s.overlay.on === false && s.camera === 'off', 3000);
    check('and it can be switched off again', !!s);

    check('the page raised no error of its own', pageErrors.length === 0, pageErrors);
  } finally {
    if (ctx) await ctx.close();
    await br.close();
    sim.proc.kill();
  }
  const t = L.tally();
  console.log(`\n${t.pass} passed, ${t.fail} failed` + (t.fail ? ':\n  ' + t.fails.join('\n  ') : ''));
  process.exit(t.fail ? 1 : 0);

})().catch((e) => { console.error(e); process.exit(2); });
