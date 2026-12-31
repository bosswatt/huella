// HUELLA r30 on the stand-in screen: the halo. The real page in a real browser reads the stand-in screen; the stand-in
// stands the halo's three pictures on its screen where the program puts them, shows them to the eye, and keeps them out
// of every camera's picture unless it is told it is a Windows that cannot. What is asked here: that the halo comes up
// for the pointer in the top left corner and then, in time, in the bottom right one, and for nothing less; that the
// same move puts it away; that its ring goes where the pointer goes and its keys stop, whole, at the edges of the
// screen; that it says what the reader makes of the thing under the pointer, boxes it, and lets go of it the moment
// the screen round it changes - and not when only the thing itself does; that its keys are the four moves; that 2
// locks a routine apart from the macro, with a ring and a counter by the pointer the while, and that the halo then
// asks for the routine's name and types it; that 4 offers what there is to send, and a figure sends it; that any
// other key puts it away; that no key pressed while it is up reaches the window in front or a recording, and a click
// made under it does both; that a press is the halo's once and to its end, whether Windows hands it over first or the
// ears hear of it first; that it is in no camera's picture, this program's own least of all - and, where it is, that
// nothing is read while it is up and it stands aside for a recording; and that it is not up while a run is on.
// What SCOPE, LOAD and SEND do with a legend is asked in kit-test.js.
// Run through run.sh, which builds the stand-in first:  ./run.sh <the source> sim
const L = require('./lib.js'), S = require('./screens.js');
const { sleep, check } = L;
const enc = encodeURIComponent;
const VK = { L: 1, BACK: 8, ENTER: 13, ESC: 27, SPACE: 32, SHIFT: 160, CTRL: 162, WIN: 91, F5: 116, A: 65, B: 66, C: 67, N: 78, S: 83, U: 85, X: 88, K1: 49, K2: 50, K3: 51, K4: 52 };
const W = 1280, H = 720;

(async () => {
  const br = await L.browser();
  const at = {};
  for (const k of ['c', 'e', 'g']) at[k] = await L.screenshot(br, S[k], L.path.join(L.WORK, 'screens', k + '.png'));
  const png = (k) => L.path.join(L.WORK, 'screens', k + '.png');
  const E = at.e;
  for (const f of ['huella-macro.json', 'huella-kit.json']) try { L.fs.unlinkSync(L.path.join(L.WORK, f)); } catch (e) {}
  L.fs.mkdirSync(L.path.join(L.WORK, 'shots'), { recursive: true });

  const port = 9396, sim = L.startSim(L.path.join(L.WORK, 'huella-sim'), port, png('e'), L.WORK);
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

    const halo = (q = '') => c.sim('/sim/halo' + q);
    const move = (x, y) => c.sim(`/sim/move?x=${x}&y=${y}`);
    const screen = (k) => c.sim('/sim/screen?png=' + enc(png(k)));
    const down = async (x, y, vk = VK.L, ms = 60) => { await c.sim(`/sim/down?x=${x}&y=${y}&vk=${vk}&ms=${ms}`); await sleep(ms + 90); };
    const key = async (vk, ms = 60) => { await c.sim(`/sim/down?vk=${vk}&ms=${ms}`); await sleep(ms + 90); };
    const corners = async (ax = 0, ay = 0, bx = W - 1, by = H - 1, gap = 70) => { await move(ax, ay); await sleep(gap); await move(640, 360); await sleep(30); await move(bx, by); await sleep(120); };
    const up = () => c.until((s) => s.halo.up, 1500);
    const gone = () => c.until((s) => !s.halo.up, 1500);
    const over = (el, ms = 6000) => c.until((s) => s.halo.at && s.halo.at.x >= el.x0 && s.halo.at.x <= el.x1 && s.halo.at.y >= el.y0 && s.halo.at.y <= el.y1, ms);
    const says = async (sel, re, ms = 3000) => { for (const end = Date.now() + ms; ; await sleep(40)) { const t = (await pg.locator(sel).innerText()).replace(/\s+/g, ' ').trim(); if (re.test(t) || Date.now() > end) return t; } };
    const same = (a, b) => !!a && !!b && a.length === 3 && b.length === 3 && a.every((v, i) => v === b[i]);
    const centre = (s) => [s.halo.ring[0] + (s.halo.ring[2] - 1) / 2, s.halo.ring[1] + (s.halo.ring[3] - 1) / 2];   // the middle of the ring
    const inside = (r) => r[0] >= 0 && r[1] >= 0 && r[0] + r[2] <= W && r[1] + r[3] <= H && r[2] > 0 && r[3] > 0;
    const keyOf = (s, k) => (s.halo.keys || []).find((x) => x.k === k);
    const shot = (name) => halo('?png=' + enc(L.path.join(L.WORK, 'shots', 'halo-' + name + '.png')));
    const INK = [0x1A, 0x1A, 0x1A], RED = [0xB3, 0x26, 0x1E], GREEN = [0x1F, 0x7A, 0x33], WHITE = [255, 255, 255];

    /* ------------------------------------------------------------ listened for, and not up */
    console.log('\nLISTENED FOR, AND NOT UP');
    let s = await c.state(), h = await halo();
    check('the program says it is r30', s.rev === 'r30', s.rev);
    check('the corners are listened for from the start, and the halo is not up - though the stand-in\'s pointer begins in one: a pointer found lying in a corner has asked for nothing', s.halo.on === true && s.halo.up === false && s.mode === 'idle' && s.halo.ptr[0] === 0 && s.halo.ptr[1] === 0, s.halo);
    check('nothing of it is on the screen, the keyboard is nobody\'s, and the camera is off', h.ring.up === false && h.plate.up === false && h.box.up === false && h.hold === false && s.camera === 'off', [h, s.camera]);
    check('the page says so: HALO is on, and how it is asked for', /HALO ON · THE POINTER IN ANY CORNER OF THE SCREEN/.test(await says('#huHalo', /ON ·/)) && await pg.locator('#huHalo').getAttribute('aria-pressed') === 'true', await says('#huHalo', /./));
    check('and that it is left out of screenshots', /HALO IN SCREENSHOTS NO · THE READER NEVER SEES IT/.test(await says('#huHaloShow', /NO ·/)), await says('#huHaloShow', /./));

    /* ------------------------------------------------------------ the corners */
    console.log('\nTHE CORNERS');
    // The pointer in a corner of the screen, any of the four, puts the halo up; the same again puts it away. For two
    // seconds after a corner has been answered the other three are not listened to - which is what keeps the move of
    // r27 and r28, the top left corner and then the bottom right, asking once and not twice.
    await move(640, 360); await sleep(300);
    await move(30, 30); await sleep(120); await move(W - 31, H - 31); await sleep(120); await move(W - 31, 30); await sleep(120); await move(30, H - 31); await sleep(200);
    check('a pointer that only comes near the corners asks for nothing', (await c.state()).halo.up === false);
    await move(640, 360); await sleep(80);
    c.sim(`/sim/down?vk=${VK.L}&ms=500`); await sleep(80);          // the left button down, and carried into a corner: something is being dragged there
    await move(W - 1, H - 1); await sleep(700);
    check('nor does a mouse that is dragging something into one - not while the button is down, and not when it is let go there', (await c.state()).halo.up === false);
    await move(640, 360); await sleep(80);
    for (const [name, x, y, ox, oy] of [['the top left', 0, 0, 2, 3], ['the top right', W - 1, 0, W - 3, 2], ['the bottom left', 0, H - 1, 3, H - 3], ['the bottom right', W - 1, H - 1, W - 3, H - 4]]) {
      await move(x, y);
      s = await up();
      h = await halo();
      check(name + ' corner: the halo is up, its ring round the pointer in the very corner and its keys whole on the screen', !!s && s.halo.up === true && h.ring.up && centre(s)[0] === x && centre(s)[1] === y && h.plate.up && inside(h.plate.rect) && h.hold === true, [s && s.halo.ring, h.plate]);
      await move(640, 360); await sleep(60);
      await move(ox, oy);
      s = await gone();
      check('and the same corner again puts it away - a pixel or two off the corner is in the corner', !!s && s.halo.up === false);
      await move(640, 360); await sleep(2100);                       // the other corners are listened to again
    }
    await move(0, 0); await up();
    await move(640, 360); await sleep(60);
    await move(W - 1, 0); await sleep(300);
    check('for two seconds after one corner has put it up another corner is not listened to: it stays up', (await c.state()).halo.up === true);
    await move(640, 360); await sleep(2100);
    await move(W - 1, 0);
    s = await gone();
    check('after that any corner puts it away', !!s);
    await move(640, 360); await sleep(2100);
    await corners();
    s = await up();
    await sleep(300);
    check('the move it took until now - the top left corner, and then the bottom right - still asks, and once: the halo is up, and stays up', !!s && (await c.state()).halo.up === true, s && s.halo);
    s = await c.state(); h = await halo();
    check('its keys are on the screen, whole, in the corner the pointer has come to', h.plate.up && inside(h.plate.rect), h.plate);
    check('and its ring is round the pointer there, in the very corner', h.ring.up && centre(s)[0] === W - 1 && centre(s)[1] === H - 1, s.halo.ring);
    await shot('corner');
    check('the keyboard is the halo\'s', h.hold === true);
    await sleep(2100);
    await corners(2, 3, W - 3, H - 4);
    s = await gone();
    await sleep(300);
    check('and the same move puts it away, once', !!s && (await c.state()).halo.up === false);
    h = await c.until(() => true, 10) && await (async () => { await sleep(120); return halo(); })();
    check('nothing of it is left on the screen, and the keyboard is given back', h.ring.up === false && h.plate.up === false && h.box.up === false && h.hold === false, h);
    // a hand that came to the corner for what is in it
    await move(640, 360); await sleep(2100);
    await move(W - 1, 0); await up();
    await down(W - 1, 0);
    s = await gone();
    check('a click in the corner the halo has just come up for puts it away again: the hand came for what is in the corner', !!s);
    await move(640, 360); await sleep(2100);
    await move(0, H - 1); await up();
    await move(300, 300); await sleep(100);
    await down(300, 300);
    await sleep(200);
    check('a click anywhere else, once the pointer has left the corner, does not: clicks go through the halo and it stays', (await c.state()).halo.up === true);
    await move(0, H - 1); await sleep(100);
    await down(0, H - 1);
    await sleep(200);
    s = await c.state();
    check('nor does a click in that corner once the pointer has been away from it - coming back to the corner has put the halo away already', s.halo.up === false, s.halo.up);
    await move(640, 360); await sleep(2100);

    /* ------------------------------------------------------------ what is on it */
    console.log('\nWHAT IS ON IT');
    await corners(); await up();
    await move(900, 600);
    s = await c.until((x) => x.halo.up && x.halo.hub === '900,600' && x.halo.keys.length === 4, 3000);
    check('over nothing that is known it says where the pointer is', !!s && s.halo.hub === '900,600' && s.halo.at === null, s && s.halo.hub);
    check('its keys are the four moves, in the order they are made: 1 SCOPE, 2 LOCK, 3 LOAD - and 4 SEND, not to be had: there is nothing to send yet', !!s && s.halo.keys.map((k) => k.k + ' ' + k.label).join() === '1 SCOPE,2 LOCK,3 LOAD,4 SEND' && keyOf(s, '4').tone === 'off' && !keyOf(s, '1').tone && !keyOf(s, '2').tone && !keyOf(s, '3').tone, s && s.halo.keys);
    let [cx, cy] = centre(s);
    check('the ring is round the pointer', cx === 900 && cy === 600, [cx, cy]);
    let e1 = await halo(`?at=${cx + s.halo.radius},${cy}`), e0 = await halo(`?at=${cx},${cy}`);
    check('the eye sees the ring, solid and in ink', same(e1.eye, INK) && e1.solid === 255, e1);
    check('and sees through the middle of it', e0.solid === 0 && same(e0.eye, WHITE), e0);
    const rad = s.halo.radius;
    let o = await c.sim(`/sim/overlay?at=${cx + rad},${cy}`);
    check('another program\'s picture of the screen does not have it', same(o.other, WHITE), o.other);
    s = await c.until((x) => x.camera === 'ok' && x.halo.frame > 0, 6000);
    check('while it is up the camera looks, and the page hands over what it reads', !!s && s.halo.reads === true && s.camera === 'ok', s && [s.camera, s.halo.reads, s.halo.frame]);
    o = await c.sim(`/sim/overlay?at=${cx + rad},${cy}`);
    check('this program\'s own frames do not have it either', same(o.own, WHITE), o.own);
    check('the page says it is up', /HALO UP · ANY KEY NOT ON IT PUTS IT AWAY/.test(await says('#huHalo', /UP ·/)) && /TAKE IT DOWN/.test(await says('#huHaloUp', /TAKE IT DOWN/)), await says('#huHalo', /./));
    check('and that the camera is looking for it', /THE HALO IS UP: THE CAMERA IS LOOKING/.test(await says('#huStrip', /HALO IS UP/)), await says('#huStrip', /./));

    /* ------------------------------------------------------------ where the pointer goes */
    console.log('\nWHERE THE POINTER GOES');
    await move(640, 360);
    s = await c.until((x) => x.halo.ptr[0] === 640 && x.halo.plate[0] + x.halo.anchor[0] === 640 && x.halo.plate[1] + x.halo.anchor[1] === 360, 1500);
    check('where there is room the keys stand round the ring, the ring round the pointer', !!s && centre(s)[0] === 640 && centre(s)[1] === 360, s && [s.halo.ring, s.halo.plate]);
    await move(5, 300);
    s = await c.until((x) => x.halo.ptr[0] === 5 && x.halo.plate[0] === 0, 1500);
    check('at the left edge the keys stop, all together and whole - and the ring goes on with the pointer', !!s && inside(s.halo.plate) && centre(s)[0] === 5 && centre(s)[1] === 300, s && [s.halo.ring, s.halo.plate]);
    await shot('edge');
    await move(640, 2);
    s = await c.until((x) => x.halo.ptr[1] === 2 && x.halo.plate[1] === 0, 1500);
    check('and at the top edge', !!s && inside(s.halo.plate) && centre(s)[1] === 2, s && [s.halo.ring, s.halo.plate]);
    await move(W - 1, 400);
    s = await c.until((x) => x.halo.ptr[0] === W - 1 && x.halo.plate[0] + x.halo.plate[2] === W, 1500);
    check('and at the right edge', !!s && inside(s.halo.plate) && centre(s)[0] === W - 1, s && [s.halo.ring, s.halo.plate]);

    /* ------------------------------------------------------------ what is under the pointer */
    console.log('\nWHAT IS UNDER THE POINTER');
    await move(E.save.x, E.save.y);
    s = await over(E.save);
    check('over a button it says so: its kind, its print, and the x,y that clicks it', !!s && s.halo.at.type === 'button' && s.halo.at.text === 'Save', s && s.halo.at);
    s = await c.until((x) => x.halo.at && /^BUTTON "Save" \d+,\d+$/.test(x.halo.hub), 2000);
    check('over its ring: BUTTON "Save" and the point', !!s && s.halo.hub === `BUTTON "Save" ${s.halo.at.x},${s.halo.at.y}`, s && s.halo.hub);
    check('its keys are the same four: none comes and goes with what the pointer is over', !!s && s.halo.keys.length === 4, s && s.halo.keys);
    const bx = s.halo.box, zb = s.halo.at.box;
    check('a box is drawn round the thing, a little way off it', bx[2] > 0 && bx[0] < zb[0] && bx[1] < zb[1] && bx[0] + bx[2] > zb[2] + 1 && bx[1] + bx[3] > zb[3] + 1 && zb[0] - bx[0] <= 8, [bx, zb]);
    e1 = await halo(`?at=${bx[0] + 2},${bx[1] + (bx[3] >> 1)}`);
    check('green, as LINCE has a button, and solid', !!e1.each[0] && same(e1.each[0].slice(0, 3), GREEN) && e1.each[0][3] === 255, e1.each);
    e0 = await halo(`?at=${bx[0] + 12},${bx[1] + 12}`);
    check('and nothing of the box lies on the thing itself', !e0.each[0] || e0.each[0][3] === 0, e0.each);
    await shot('save');
    await move(E.email.x0 + 30, E.email.y);
    s = await over(E.email);
    s = await c.until((x) => x.halo.at && x.halo.at.type === 'field' && /^FIELD/.test(x.halo.hub), 2000);
    h = await halo();
    const gen0 = [h.ring.gen, h.plate.gen, h.box.gen], r0 = s && [s.halo.ring[0], s.halo.plate[0]];
    await move(E.email.x1 - 30, E.email.y); await sleep(250);
    s = await c.state(); h = await halo();
    check('moved along inside one thing, the ring and the keys are moved and not drawn again - and the box stays where it is', h.ring.gen === gen0[0] && h.plate.gen === gen0[1] && h.box.gen === gen0[2] && !!r0 && s.halo.ring[0] !== r0[0] && s.halo.plate[0] !== r0[1] && s.halo.at && s.halo.at.type === 'field', [gen0, h.ring.gen, h.plate.gen, h.box.gen, r0, s.halo.ring]);
    await move(E.tick.x, E.tick.y);
    s = await c.until((x) => x.halo.at && x.halo.at.type === 'box' && /^BOX/.test(x.halo.hub), 3000);
    check('a thing with no print of its own is said by what it stands beside', !!s && /^BOX left of "Remember me" \d+,\d+$/.test(s.halo.hub), s && s.halo.hub);
    await move(E.l1.x, E.l1.y);
    s = await c.until((x) => x.halo.at && x.halo.at.type === 'link' && /^LINK/.test(x.halo.hub), 3000);
    check('a link is a link', !!s && /^LINK "Open the single line/.test(s.halo.hub), s && s.halo.hub);
    await shot('link');
    await move(900, 600);
    s = await c.until((x) => x.halo.at === null && x.halo.hub === '900,600', 2000);
    h = await halo();
    check('off the thing the box goes', !!s && h.box.up === false, h.box);

    /* ------------------------------------------------------------ the screen changes under it */
    console.log('\nTHE SCREEN CHANGES UNDER IT');
    await move(E.name.x, E.name.y);
    s = await over(E.name);
    check('over the first field', !!s && s.halo.at.type === 'field', s && s.halo.at);
    let lost = 0, looks = 0;
    await screen('g');                                               // the same desk with a caret in that field: the thing itself has changed, the screen round it has not
    for (const end = Date.now() + 900; Date.now() < end; await sleep(15)) { looks++; if (!(await c.state()).halo.at) lost++; }
    check('a change inside the thing - a caret come up in the field - does not make the halo let go of it', lost === 0 && looks > 10, [lost, looks]);
    await screen('c');                                               // another page altogether
    s = await c.until((x) => x.halo.at === null, 1500);
    check('the screen changes round it: the halo says nothing of the thing any more', !!s && s.halo.at === null, s && s.halo.at);
    h = await halo();
    check('and its box is off the screen', h.box.up === false, h.box);
    await screen('e');
    s = await over(E.name);
    check('the thing back, and read again: the halo has it again', !!s && s.halo.at.type === 'field', s && s.halo.at);

    /* ------------------------------------------------------------ the overlay, under it */
    console.log('\nTHE OVERLAY, SWITCHED ON UNDER IT');
    await halo('?clear=1');
    await pg.locator('#huOver').click();
    s = await c.until((x) => x.overlay.on === true, 2000);
    check('the overlay is switched on the page and nowhere else: the halo has no key for it', !!s && s.halo.up === true && s.halo.keys.every((k) => !/OVERLAY/.test(k.label)), s && s.halo.keys);
    let o2 = await (async () => { for (const end = Date.now() + 9000; ; await sleep(40)) { const v = await c.sim('/sim/overlay'); if (v.up && v.marks.length > 5 && v.marks.every((m) => m.live) || Date.now() > end) return v; } })();
    check('its marks go up, with the halo over them', o2.up && o2.marks.length > 5, o2.marks.length);
    const own = await pg.evaluate(() => window.HUELLA.view().zones.filter((z) => /SCOPE|LOCK|LOAD|SEND/.test(z.text || '')).length);
    check('the reader has read nothing of the halo: no zone with its print', own === 0, own);
    await shot('overlay');
    await pg.locator('#huOver').click();
    s = await c.until((x) => x.overlay.on === false, 2000);
    check('off again, and the halo still up', !!s && s.halo.up === true);

    /* ------------------------------------------------------------ any other key */
    console.log('\nANY OTHER KEY PUTS IT AWAY');
    await key(VK.SHIFT);
    check('Shift alone is not a key of the halo\'s: it stays up', (await c.state()).halo.up === true);
    await key(VK.X);
    s = await c.state(); h = await halo();
    check('X is not on it: the halo is away', s.halo.up === false && h.ring.up === false && h.plate.up === false);
    check('and X went no further: not to the window in front', h.through.length === 0, h.through);
    check('the keyboard is given back once the key is up', h.hold === false);
    await key(VK.A);
    h = await halo();
    check('with the halo away a key goes to the window in front as it always did', h.through.join() === 'A', h.through);
    await halo('?clear=1');
    await corners(); await up();
    await key(VK.ESC);
    s = await c.state(); h = await halo();
    check('Esc puts it away, and goes no further', s.halo.up === false && h.through.length === 0, [s.halo.up, h.through]);
    await corners(); await up();
    c.sim(`/sim/down?vk=${VK.CTRL}&ms=400`); await sleep(80);
    await key(VK.C); await sleep(350);
    s = await c.state(); h = await halo();
    check('Ctrl+C is a chord meant for the program in front: it goes there as it is, and the halo goes', s.halo.up === false && h.through.join() === 'CTRL+C', [s.halo.up, h.through]);
    await halo('?clear=1'); await c.sim('/sim/app?clear=1');
    await corners(); await up();
    c.sim(`/sim/down?vk=${VK.WIN}&ms=400`); await sleep(80);
    await key(VK.S); await sleep(350);
    s = await c.state(); h = await halo();
    check('a key pressed under Win is Windows\' own business: it goes there, and the halo stays', s.halo.up === true && h.through.join() === 'WIN+S', [s.halo.up, h.through]);
    await halo('?clear=1');
    await key(VK.F5);
    s = await c.state();
    check('a function key is not the halo\'s: it goes to the window in front, and the halo goes', s.halo.up === false && (await c.sim('/sim/app')).join() === 'F5', await c.sim('/sim/app'));
    await c.sim('/sim/app?clear=1'); await halo('?clear=1');

    /* ------------------------------------------------------------ 2 locks a routine */
    console.log('\n2 LOCKS A ROUTINE');
    await c.api('/api/set?rec=0&play=0', null);
    await corners(); await up();
    await key(VK.K2);
    s = await c.until((x) => x.mode === 'rec', 2000);
    check('2: a routine is being locked', !!s && s.mode === 'rec' && s.arm === 0 && s.kit.lock.on === true, s && [s.mode, s.kit.lock]);
    check('and the halo is away: the keyboard is the user\'s', !!s && s.halo.up === false && (await halo()).hold === false);
    check('2 itself is no part of it', s.steps.length === 0 && s.kit.lock.n === 0, s.steps);
    await move(900, 600);
    s = await c.until((x) => x.halo.aside === true && x.halo.ring[2] > 0 && x.halo.hub === 'LOCK 0' && centre(x)[0] === 900, 2000);
    h = await halo();
    check('what stays by the pointer is its ring, and a counter over it - and they take no key', !!s && centre(s)[1] === 600 && h.hold === false && h.ring.up && h.plate.up && !h.box.up && s.halo.keys.length === 0, s && [s.halo.hub, s.halo.ring, h.hold]);
    let [cx2, cy2] = centre(s);
    e1 = await halo(`?at=${cx2 - rad},${cy2}`);
    check('the ring is red while a routine is being locked', same(e1.eye, RED), e1);
    await key(VK.A); await key(VK.B); await sleep(150);
    s = await c.until((x) => x.halo.hub === 'LOCK 1', 2000); h = await halo();
    check('what is typed now reaches the window in front, and the counter fills', !!s && s.kit.lock.n === 1 && h.through.join() === 'A,B', [s && s.halo.hub, h.through]);
    let cam = await c.sim(`/sim/overlay?at=${cx2 - rad},${cy2}`);
    check('the camera looks while a routine is locked, and has none of this in its pictures - nor has any other program', (await c.state()).camera === 'ok' && same(cam.own, WHITE) && same(cam.other, WHITE), cam);
    await shot('lock');
    await corners();
    s = await up();
    s = await c.until((x) => x.halo.up && keyOf(x, '2') && keyOf(x, '2').label === 'END LOCK', 2000);
    check('a corner while it is on: the halo is up, 2 would end the LOCK, in red - and nothing else is to be had', !!s && s.mode === 'rec' && keyOf(s, '2').tone === 'rec' && keyOf(s, '1').tone === 'off' && keyOf(s, '3').tone === 'off' && keyOf(s, '4').tone === 'off', s && s.halo.keys);
    await key(VK.SHIFT); await key(VK.X); await sleep(150);
    s = await c.state(); h = await halo();
    check('X puts the halo away - and is not the routine\'s, nor the Shift before it, nor let through', s.halo.up === false && s.kit.lock.n === 1 && h.through.join() === 'A,B', [s.kit.lock.n, h.through]);
    await corners(); await up();
    await move(E.save.x, E.save.y); await over(E.save);
    await down(E.save.x, E.save.y);
    s = await c.until((x) => x.kit.lock.n === 2, 3000);
    check('a click made under the halo goes through it and is the routine\'s like any other', !!s && s.halo.up === true, s && s.kit.lock);
    await key(VK.K2);
    s = await c.until((x) => x.mode === 'idle' && x.halo.menu === 'name' && keyOf(x, 'NAME'), 2000);
    check('2: the LOCK is ended, and the halo asks what the routine is called', !!s && s.halo.up === true && s.halo.hub === 'WHAT IS THIS ROUTINE CALLED?' && keyOf(s, 'NAME').label === '_' && keyOf(s, 'ENTER').label === 'SAVE', s && [s.halo.hub, s.halo.keys]);
    check('the macro is as it was: the routine\'s steps are not its steps', s.steps.length === 0 && (await c.macro()).steps.length === 0, s.steps);
    check('the routine is kept already, under a name of its own for now: what was typed, and the click', s.kit.routines.length === 1 && /^ROUTINE \d+$/.test(s.kit.routines[0].name) && s.kit.routines[0].lines.join(' | ') === `TYPE "ab" | CLICK ${E.save.x},${E.save.y}`, s.kit.routines);
    for (const vk of [VK.S, VK.U, VK.N]) await key(vk, 40);
    c.sim(`/sim/down?vk=${VK.SHIFT}&ms=300`); await sleep(70); await key(VK.X, 40); await sleep(220);
    await key(VK.BACK, 40); await key(VK.SPACE, 40); await key(VK.K1, 40); await sleep(80);
    s = await c.until((x) => keyOf(x, 'NAME') && keyOf(x, 'NAME').label === 'sun 1_', 2000); h = await halo();
    check('what is typed now is its name - letters, a capital under Shift and Backspace to take it out again, a figure - and none of it reaches the window in front', !!s && s.halo.text === 'sun 1' && s.kit.scope.on === false && h.through.join() === 'A,B', [(await c.state()).halo.text, h.through]);
    await shot('name');
    await key(VK.ENTER);
    s = await c.until((x) => x.halo.menu === '' && x.kit.routines[0].name === 'sun 1' && keyOf(x, '4') && !keyOf(x, '4').tone, 2000);
    check('Enter: that is its name, the halo says so, and stays for the next thing - and 4 can be had now', !!s && s.halo.up === true && /^LOCKED "SUN 1": 2 COMMANDS$/.test(s.halo.say), s && [s.halo.up, s.halo.say, s.kit.routines[0].name]);
    check('the page has it in the box that is copied, in the form a list is written in', s.kit.text.includes(`ROUTINE "sun 1"\nTYPE "ab"\nCLICK ${E.save.x},${E.save.y}\nEND\n`) && (await pg.locator('#huKitText').inputValue()) === s.kit.text, s.kit.text);
    check('and in its list, with its name and SEND', (await pg.locator('#huRoutines .hu-name').inputValue()) === 'sun 1' && /SEND\s*2 COMMANDS/.test(await says('#huRoutines .hu-send', /SEND/)), await says('#huRoutines', /./));
    const kept = JSON.parse(L.fs.readFileSync(L.path.join(L.WORK, 'huella-kit.json'), 'utf8'));
    check('and it is kept in a file beside the macro\'s', kept.routines.length === 1 && kept.routines[0].name === 'sun 1' && kept.routines[0].cmds.length === 2, kept.routines);
    await key(VK.ESC); await gone();

    /* ------------------------------------------------------------ LOCK from the page */
    console.log('\nLOCK, FROM THE PAGE, WITH ITS WAIT');
    await halo('?clear=1');
    await c.api('/api/set?rec=2000', null);
    await pg.locator('#huLock').click();
    s = await c.until((x) => x.mode === 'rec' && x.arm > 0 && x.kit.lock.on, 2000);
    check('LOCK on the page: a routine is to be locked, after the wait set for a recording', !!s, (await c.state()).kit.lock);
    await corners(); await up();
    s = await c.until((x) => x.halo.up && /^RECORDING IN \d$/.test(x.halo.hub) && keyOf(x, '2') && keyOf(x, '2').label === 'CALL OFF', 2000);
    check('the halo, put up during the wait, says how long is left - and 2 would call it off', !!s, (await c.state()).halo);
    s = await c.until((x) => x.mode === 'rec' && x.arm === 0 && x.halo.up === false, 4000);
    check('the wait left to run out: the routine begins and the halo goes of itself', !!s, (await c.state()).halo);
    await key(VK.C); await sleep(150);
    await key(VK.F5);
    s = await c.until((x) => x.mode === 'idle' && x.halo.menu === 'name', 2000);
    check('a function key ends it as it ends any recording - and the halo comes up of itself to ask its name', !!s && s.halo.up === true && s.kit.routines.length === 2, s && [s.halo.up, s.kit.routines.length]);
    await key(VK.ESC);
    s = await gone();
    check('Esc: the routine keeps the name it was given, and the halo goes', !!s && /^ROUTINE \d+$/.test(s.kit.routines[1].name) && s.kit.routines[1].lines.join() === 'TYPE "c"', s && s.kit.routines[1]);
    await c.sim('/sim/app?clear=1'); await halo('?clear=1');
    await c.api('/api/set?rec=0', null);

    /* ------------------------------------------------------------ 4 sends */
    console.log('\n4 SENDS');
    await c.sim('/sim/log?clear=1');
    await corners(); await up();
    await key(VK.K4);
    s = await c.until((x) => x.halo.menu === 'send' && x.halo.keys.length === 2, 2000);
    check('4: what there is to send comes up in place of the four keys, each under its figure - the newest first', !!s && s.halo.hub === 'SEND WHICH?' && s.halo.keys.map((k) => k.k + ' ' + k.label).join() === `1 ${s.kit.routines[1].name},2 sun 1`, s && s.halo.keys);
    await shot('send');
    await key(VK.K2, 150);
    s = await c.until((x) => x.mode === 'idle' && x.last.state === 'done', 8000);
    const log = await c.sim('/sim/log');
    check('2: that one is sent - the hands type what was typed and make the click, in that order', !!s && s.last.ok === true && /^SENT "sun 1": 2 COMMANDS IN /.test(s.last.msg) && log.filter((e) => e.char).map((e) => e.char).join('') === 'ab'
      && log.findIndex((e) => e.button === 'left' && e.x === E.save.x && e.y === E.save.y) > log.findIndex((e) => e.char === 'b'), [s && s.last, log]);
    check('the halo is away, and says by the pointer how it went', !!s && s.halo.up === false && /^SENT "SUN 1"/.test(s.halo.say) && s.camera === 'off', s && [s.halo.up, s.halo.say, s.camera]);
    check('the page did not run it: nothing was looked for', (await c.state()).play.at.text === '' && (await c.state()).steps.length === 0);
    await sleep(300);
    check('and the halo did not come up after it', (await c.state()).halo.up === false);

    /* ------------------------------------------------------------ heard twice */
    // On the real thing a key of the halo's is heard of twice: Windows hands it over, and the ears find it down in
    // Windows' table of keys. Which comes first is not this program's to say - and a press may be too short for the
    // ears to find at all. Whichever way round, the press is the halo's once, and to its end.
    console.log('\nA KEY WINDOWS HANDS OVER BEFORE THE EARS HEAR OF IT');
    await halo('?clear=1');
    const rn = (await c.state()).kit.routines.length;
    await move(640, 360); await sleep(60);
    await corners(); await up();
    await c.sim(`/sim/down?vk=${VK.K2}&ms=160&late=70`);
    s = await c.until((x) => x.mode === 'rec', 2000);
    check('2, which the ears find down only a moment after Windows handed it over: a routine is being locked, and the halo away', !!s && s.halo.up === false, s && [s.mode, s.halo.up]);
    await sleep(40);
    check('the keyboard is still the halo\'s: the key is down, though the ears have yet to hear of it', (await halo()).hold === true);
    await sleep(330);
    s = await c.state(); h = await halo();
    check('2 is no part of the routine, late as the ears were', s.mode === 'rec' && s.kit.lock.n === 0 && s.steps.length === 0, s.steps);
    check('and with the key up the keyboard is given back', h.hold === false && h.through.length === 0, h);
    await key(VK.A); await sleep(100);
    s = await c.state(); h = await halo();
    check('what is typed after it is the routine\'s, and reaches the window in front', s.kit.lock.n === 1 && s.steps[0].typed === 'a' && h.through.join() === 'A', [s.steps, h.through]);
    await corners(); await up();
    c.sim(`/sim/down?vk=${VK.X}&ms=520`); await sleep(130);
    s = await c.state(); h = await halo();
    check('X held down: the halo is away at once, and the keyboard its own until the key comes up', s.halo.up === false && h.hold === true, [s.halo.up, h.hold]);
    await key(VK.B, 80);
    s = await c.state(); h = await halo();
    check('a key pressed before it has: Windows hands that one to nobody either - and it is no part of the routine', h.hold === true && h.through.join() === 'A' && s.steps.length === 1 && s.steps[0].typed === 'a', [h.through, s.steps.map((x) => x.typed)]);
    await sleep(450);
    check('X up: the keyboard is given back', (await halo()).hold === false);
    await key(VK.C); await sleep(100);
    s = await c.state(); h = await halo();
    check('and the next key is the user\'s again: typed, and the routine\'s', h.through.join() === 'A,C' && s.steps.length === 1 && s.steps[0].typed === 'ac', [h.through, s.steps.map((x) => x.typed)]);
    await key(VK.F5);
    s = await c.until((x) => x.mode === 'idle' && x.halo.menu === 'name', 2000);
    check('the LOCK ended, the routine is what was typed into the window, and nothing else', !!s && s.kit.routines.length === rn + 1 && s.kit.routines[rn].lines.join() === 'TYPE "ac"' && s.steps.length === 0, s && s.kit.routines[rn]);
    await key(VK.ESC); await gone();
    await c.sim('/sim/app?clear=1'); await halo('?clear=1');
    await corners(); await up();
    await c.sim(`/sim/down?vk=${VK.X}&ms=30&late=30`);
    s = await gone();
    check('a tap too short for the ears to find at all: Windows handed it over, and the halo is away', !!s);
    await sleep(60);
    check('the keyboard is kept a moment, for the ears to hear of the key', (await halo()).hold === true);
    await sleep(500);
    h = await halo();
    check('and given back when they have not: no key is waited for longer than that', h.hold === false && h.through.length === 0, h);
    await key(VK.A);
    h = await halo();
    check('a key after it goes to the window in front', h.through.join() === 'A', h.through);
    await halo('?clear=1'); await c.sim('/sim/log?clear=1');
    await corners(); await up();
    await c.sim(`/sim/down?vk=${VK.K4}&ms=640&n=4&echo=1`); await sleep(760);
    s = await c.state();
    check('4 held until the keyboard repeats it, on a "Windows" that hands over every repeat: one press - what there is to send is up, and none of it was sent', s.halo.up === true && s.halo.menu === 'send' && s.halo.keys.length === 3 && s.mode === 'idle' && (await c.sim('/sim/log')).length === 0, [s.halo.up, s.halo.menu, s.mode]);
    await key(VK.ESC);
    s = await gone();
    check('and Esc, which is no figure on it, puts it away with nothing sent', !!s && s.mode === 'idle' && (await c.sim('/sim/log')).length === 0);

    /* ------------------------------------------------------------ in pictures of the screen */
    console.log('\nWHERE IT IS IN PICTURES OF THE SCREEN');
    await move(640, 360); await sleep(80);
    await pg.locator('#huHaloShow').click();
    s = await c.until((x) => x.halo.show === true, 2000);
    check('HALO IN SCREENSHOTS, pressed on the page: yes', !!s && s.halo.seen === true && /YES · NOTHING IS READ WHILE IT IS UP/.test(await says('#huHaloShow', /YES/)), await says('#huHaloShow', /./));
    await corners(); s = await up();
    await move(E.save.x, E.save.y); await sleep(700);
    s = await c.state();
    check('up, it reads nothing: the camera is off and it says only where the pointer is', s.halo.up === true && s.halo.reads === false && s.camera === 'off' && s.halo.at === null, [s.camera, s.halo.at, s.halo.keys]);
    [cx, cy] = centre(s);
    o = await c.sim(`/sim/overlay?at=${cx + rad},${cy}`);
    check('another program\'s picture of the screen has it', same(o.other, INK), o.other);
    await pg.locator('#huOver').click();                            // the overlay on: the camera looks - and has the halo in its picture
    await c.until((x) => x.overlay.on === true, 2000);
    await sleep(900);
    const f0 = (await c.sim('/sim/overlay')).frames;
    await screen('g'); await sleep(700);
    const f1 = (await c.sim('/sim/overlay')).frames;
    check('with the overlay on and the halo in the camera\'s picture, no frame is taken while it is up', f1 === f0, [f0, f1]);
    await key(VK.X); await gone();
    const f2 = await (async () => { for (const end = Date.now() + 4000; ; await sleep(40)) { const v = (await c.sim('/sim/overlay')).frames; if (v > f1 || Date.now() > end) return v; } })();
    check('the halo away, the camera takes frames again', f2 > f1, [f1, f2]);
    const own2 = await pg.evaluate(() => window.HUELLA.view().zones.filter((z) => /SCOPE|LOCK|LOAD|SEND/.test(z.text || '')).length);
    check('and none of them has the halo in it: the reader has read nothing of it', own2 === 0, own2);
    await pg.locator('#huOver').click(); await c.until((x) => x.overlay.on === false, 2000);
    await screen('e');
    await corners(); await up();
    await key(VK.K2);
    s = await c.until((x) => x.mode === 'rec', 2000);
    check('2: the routine begins, and the halo stands aside for it at once', !!s && s.halo.up === false);
    await move(900, 600); await sleep(250);
    s = await c.state(); h = await halo();
    check('with no ring and no counter by the pointer: the camera could not be kept from them', s.halo.aside === false && !h.ring.up && !h.plate.up, [s.halo.aside, h.ring, h.plate]);
    await corners(); await sleep(200);
    s = await c.state();
    check('nor can it be asked for while that recording is on', s.mode === 'rec' && s.halo.up === false && s.halo.may === false, s.halo);
    check('the page says why its button is no use just now', /NOT DURING A RECORDING/.test(await says('#huHaloUp', /NOT DURING/)) && await pg.locator('#huHaloUp').isDisabled(), await says('#huHaloUp', /./));
    await key(VK.F5);
    s = await c.until((x) => x.mode === 'idle', 2000);
    check('ended with a function key, and nothing shown: nothing was locked, and the halo has no name to ask for', !!s && s.halo.up === false && s.halo.menu === '', s && s.halo);
    await c.sim('/sim/app?clear=1');
    await pg.locator('#huHaloShow').click();
    s = await c.until((x) => x.halo.show === false, 2000);
    check('HALO IN SCREENSHOTS pressed again: left out, as it started', !!s && s.halo.seen === false);

    /* ------------------------------------------------------------ a Windows that cannot leave it out */
    console.log('\nA WINDOWS THAT CANNOT LEAVE IT OUT OF PICTURES');
    await halo('?hides=0');
    s = await c.until((x) => x.halo.blind === true, 2000);
    check('the program is told, and says so', !!s && s.halo.seen === true && s.halo.show === false, s && s.halo);
    check('the page says so, and its switch is no use', /YES · THIS WINDOWS CANNOT LEAVE IT OUT/.test(await says('#huHaloShow', /CANNOT/)) && await pg.locator('#huHaloShow').isDisabled() && /cannot leave the halo out of pictures/.test(await says('#huHaloNote', /cannot/)), await says('#huHaloShow', /./));
    await corners(); s = await up();
    await sleep(400); s = await c.state();
    check('the halo comes up all the same, and reads nothing', s.halo.up === true && s.halo.reads === false && s.camera === 'off', [s.halo.up, s.halo.reads, s.camera]);
    await key(VK.X); await gone();
    await halo('?hides=1');
    s = await c.until((x) => x.halo.blind === false, 2000);
    check('a Windows that can: back as it was', !!s && s.halo.seen === false);

    /* ------------------------------------------------------------ switched off, and put up from the page */
    console.log('\nSWITCHED OFF, AND PUT UP FROM THE PAGE');
    await pg.locator('#huHalo').click();
    s = await c.until((x) => x.halo.on === false, 2000);
    check('HALO pressed on the page: the corners are not listened for', !!s && /OFF · THE CORNERS ARE NOT LISTENED FOR/.test(await says('#huHalo', /OFF/)), await says('#huHalo', /./));
    await corners(); await sleep(200);
    check('and ask for nothing', (await c.state()).halo.up === false);
    await move(640, 360); await sleep(80);
    await pg.locator('#huHaloUp').click();
    s = await up();
    check('PUT IT UP, on the page, puts it up without them', !!s && s.halo.up === true);
    await pg.locator('#huHaloUp').click();
    s = await gone();
    check('and TAKE IT DOWN takes it down', !!s);
    await pg.locator('#huHalo').click();
    s = await c.until((x) => x.halo.on === true, 2000);
    await corners(); s = await up();
    check('switched on again, a corner brings it up', !!s);
    await key(VK.X); await gone();
    await halo('?fail=' + enc('the stand-in was told it cannot'));
    s = await c.until((x) => x.halo.err !== '', 2000);
    await corners(); await sleep(250);
    s = await c.state(); h = await halo();
    check('a machine that cannot put it on the screen: asked for, it does not come up - and takes no key', s.halo.up === false && s.halo.may === false && h.hold === false && h.ring.up === false && h.plate.up === false, [s.halo.err, s.halo.up, h.hold]);
    check('the page says so', /NOT ON THE SCREEN/.test(await says('#huHalo', /NOT ON/)) && /could not be put on the screen/.test(await says('#huHaloNote', /could not/)) && await pg.locator('#huHaloUp').isDisabled(), await says('#huHalo', /./));
    await halo('?fail=');
    await c.until((x) => x.halo.err === '', 2000);

    check('the page raised no error of its own', pageErrors.length === 0, pageErrors);
  } finally {
    if (ctx) await ctx.close();
    await br.close();
    sim.proc.kill();
    L.fs.writeFileSync(L.path.join(L.WORK, 'halo-sim.log'), sim.log());
  }
  const t = L.tally();
  console.log(`\n${t.pass} passed, ${t.fail} failed` + (t.fail ? ':\n  ' + t.fails.join('\n  ') : ''));
  process.exit(t.fail ? 1 : 0);

})().catch((e) => { console.error(e); process.exit(2); });
