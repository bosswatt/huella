// HUELLA r30 on the stand-in screen: the four moves, with a legend. The real page in a real browser reads the stand-in
// screen; the stand-in brings a label up under a pointer at rest, as for HOVER, has a clipboard, and logs everything
// the hands do. What is asked here: that 1 on the halo has the pointer go round the window it was asked for in, and
// only that window, with nothing drawn on the screen and nothing pressed; that it ends of itself and says so; that
// what it leaves is a legend of every named thing of that window, each with the point that clicks it; that the halo
// then says what thing of the legend the pointer is on; that a routine locked afterwards has its clicks by those
// names, and a stroke that bends kept as it was drawn; that the legend and the routines stand on the page as one
// block of print, and that the block reads back as it is; that a list comes in from the page's box and from the
// clipboard - wrapped as a chat wraps it, or bare - and that one line that cannot be read keeps the whole list out,
// and is said with its number; that a list is sent with the camera off and no bar on the screen, the hands doing
// what each line says, in order and where it says; that two clicks on one spot are not made a double click; and that
// Esc, or a key of the row, stops it where it is. And, since r30: that the block says how a list is written, in lines
// of its own that read back as nothing; that a paste written that way - two lists, each between LIST and END, with
// PACE, DO and a remark - is taken in as it says; that a name one letter out is not read, and the name the legend has
// is said; and that a press and its letting go are put where the stand-in's hook heard them, not where the pointer
// has got to by the time the ears look: the stand-in's pointer is made to be somewhere else by then.
// Run through run.sh, which builds the stand-in first:  ./run.sh <the source> sim
const L = require('./lib.js'), S = require('./screens.js');
const { sleep, check } = L;
const enc = encodeURIComponent;
const VK = { L: 1, R: 2, ENTER: 13, ESC: 27, SHIFT: 160, CTRL: 162, F5: 116, A: 65, I: 73, R_: 82, T: 84, Z: 90, K1: 49, K2: 50, K3: 51, K4: 52 };
const W = 1280, H = 720;

(async () => {
  const br = await L.browser();
  const at = {};
  for (const k of ['c', 'e']) at[k] = await L.screenshot(br, S[k], L.path.join(L.WORK, 'screens', k + '.png'));
  const png = (k) => L.path.join(L.WORK, 'screens', k + '.png');
  const E = at.e;
  for (const f of ['huella-macro.json', 'huella-kit.json']) try { L.fs.unlinkSync(L.path.join(L.WORK, f)); } catch (e) {}
  L.fs.mkdirSync(L.path.join(L.WORK, 'shots'), { recursive: true });

  const port = 9397, sim = L.startSim(L.path.join(L.WORK, 'huella-sim'), port, png('e'), L.WORK);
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
    const down = async (x, y, vk = VK.L, ms = 60) => { await c.sim(`/sim/down?x=${x}&y=${y}&vk=${vk}&ms=${ms}`); await sleep(ms + 90); };
    const key = async (vk, ms = 60) => { await c.sim(`/sim/down?vk=${vk}&ms=${ms}`); await sleep(ms + 90); };
    const corners = async () => { await move(0, 0); await sleep(70); await move(640, 360); await sleep(30); await move(W - 1, H - 1); await sleep(120); };
    const up = () => c.until((s) => s.halo.up, 1500);
    const gone = () => c.until((s) => !s.halo.up, 1500);
    const says = async (sel, re, ms = 3000) => { for (const end = Date.now() + ms; ; await sleep(40)) { const t = (await pg.locator(sel).first().innerText()).replace(/\s+/g, ' ').trim(); if (re.test(t) || Date.now() > end) return t; } };
    const clip = (text) => fetch(c.base + '/sim/clip', { method: 'POST', body: text });
    const hands = async () => (await c.sim('/sim/log')).map((e) => e.char ? 'char ' + e.char : e.key ? (e.down ? 'down ' : 'up ') + e.key : e.wheel ? `wheel ${e.x},${e.y} ${e.dy}` : `${e.press ? 'press' : 'let go'} ${e.button} ${e.x},${e.y}`);
    const shot = (name) => halo('?png=' + enc(L.path.join(L.WORK, 'shots', 'kit-' + name + '.png')));
    const leg = (s, name) => s.kit.legend.find((e) => e.name === name);
    const near = (e, el) => !!e && Math.abs(e.x - el.x) <= 3 && Math.abs(e.y - el.y) <= 3;
    const WHITE = [255, 255, 255];
    // the stand-in's labels: small pictures of print, drawn by the browser as a label is
    const tipOf = async (name, lines) => {
      const cx = await br.newContext({ viewport: { width: 500, height: 80 }, deviceScaleFactor: 1 }), p_ = await cx.newPage();
      await p_.setContent(`<!doctype html><meta charset="utf-8"><body style="margin:0;background:#fff"><div id="tip" style="display:inline-block;white-space:nowrap;font:12px 'Segoe UI',Arial,Helvetica,sans-serif;color:#1a1a1a;background:#fff;border:1px solid #767676;padding:5px 8px;line-height:17px">${lines.join('<br>')}</div>`);
      const f = L.path.join(L.WORK, 'screens', 'tip-' + name + '.png');
      await p_.locator('#tip').screenshot({ path: f });
      await cx.close();
      return f;
    };
    const rc = (b, more) => Object.assign({ X: b.x0, Y: b.y0, W: b.x1 - b.x0, H: b.y1 - b.y0 }, more);
    const T_ = {};
    for (const [k, lines] of Object.entries({ select: ['Select tool'], rect: ['Rectangle (R)'], tri: ['Triangle'], menu: ['Menu'], card: ['Card reader'], down: ['Download (Ctrl+S)'] })) T_[k] = await tipOf(k, lines);
    await fetch(c.base + '/sim/tips', { method: 'POST', body: JSON.stringify([rc(E.ic0, { Png: T_.select }), rc(E.ic1, { Png: T_.rect }), rc(E.ic2, { Png: T_.tri }), rc(E.ic5, { Png: T_.menu }), rc(E.ic10, { Png: T_.card }), rc(E.ic11, { Png: T_.down })]) });
    await fetch(c.base + '/sim/names', { method: 'POST', body: JSON.stringify([]) });
    await c.sim('/sim/tips?win=0,0,600,720');                         // the "window" in front is the left of the screen: the dark panel and the links stand outside it
    await c.api('/api/set?rec=0&play=0', null);

    /* ------------------------------------------------------------ SCOPE */
    console.log('\nSCOPE');
    let s = await c.state(), h;
    check('to begin with there is no legend, no routine and no list - and the page says what makes each', s.kit.legend.length === 0 && s.kit.routines.length === 0 && s.kit.lists.length === 0 && /# none yet: SCOPE makes it/.test(s.kit.text) && /# no routines yet: LOCK makes one/.test(s.kit.text), s.kit.text);
    await move(640, 360); await sleep(2300);                         // the stand-in's pointer starts in the top left corner: that is let go stale first
    await corners(); await up();
    await move(300, 600); await sleep(150);
    await c.sim('/sim/log?clear=1'); await c.sim('/sim/walk?clear=1');
    const t0 = Date.now();
    await key(VK.K1);
    s = await c.until((x) => x.kit.scope.on, 2000);
    check('1: SCOPE is on, over the window the pointer was in - and the halo is away', !!s && s.halo.up === false && s.kit.scope.win.join() === '0,0,600,720' && s.kit.scope.title === 'Sim Window', s && s.kit.scope);
    check('the overlay does the work, with its names and the walk - and is not to be drawn', !!s && s.overlay.on && s.overlay.dark && s.overlay.hover && s.overlay.names, s && [s.overlay.on, s.overlay.dark, s.overlay.hover, s.overlay.names]);
    check('the page says so, on its button and in its strip', /STOP SCOPE/.test(await says('#huScope', /STOP/)) && /^SCOPE.* — THE POINTER GOES ROUND WHAT HAS NO NAME/.test(await says('#huStrip', /SCOPE/)), await says('#huStrip', /./));
    // It says what it is doing, from the first moment to the last: on a ring that goes with the pointer - which the
    // eye sees and no camera does - and on the page.
    let hA = await c.sim('/sim/halo');
    check('and at once there is a ring by the pointer that says what SCOPE is doing: reading the screen', s.halo.aside === true && /^SCOPE: READING THE SCREEN$/.test(s.kit.scope.says) && hA.ring.up && hA.plate.up && hA.hold === false, [s.halo.aside, s.kit.scope.says, hA.ring.up, hA.plate.up, hA.hold]);
    let drawn = 0, looks = 0, went = false, ringed = 0, mid = null;
    const said = [];
    for (const end = Date.now() + 90000; Date.now() < end; await sleep(100)) {
      s = await c.state();
      const o = await c.sim('/sim/overlay');
      looks++; if (o.up) drawn++;
      went = went || s.kit.scope.walk === 'go';
      if (!s.kit.scope.on) break;
      if (said[said.length - 1] !== s.kit.scope.says) said.push(s.kit.scope.says);
      const hh = await c.sim('/sim/halo');
      if (hh.ring.up && hh.plate.up && s.halo.hub === s.kit.scope.says) ringed++;
      if (!mid && /^SCOPE 4 OF \d+/.test(s.kit.scope.says)) {       // in the middle of the walk: where the ring is, and who sees it
        await sleep(350);                                             // the pointer has only just been put on that thing: it rests there a while
        for (let i = 0; i < 6 && !mid; i++) {
          const h0 = await c.sim('/sim/halo'), r = h0.ring.rect, cx = r[0] + (r[2] - 1) / 2, cy = r[1] + (r[3] - 1) / 2;
          const at = Math.round(cx + s.halo.radius) + ',' + Math.round(cy);
          const e = await c.sim('/sim/halo?at=' + at), cam = await c.sim('/sim/overlay?at=' + at), h1 = await c.sim('/sim/halo');
          if (h0.ring.up && [e, h1].every((h) => h.ring.up && h.ring.rect.join() === r.join() && h.ptr.join() === h0.ptr.join())) mid = { p: h0.ptr, c: [cx, cy], e, cam };   // nothing moved while it was looked at
          else await sleep(120);
        }
        await shot('scope-going');
      }
    }
    const took = Date.now() - t0;
    check('the pointer went round, and SCOPE ended of itself', went && !s.kit.scope.on && /^SCOPE DONE: \d+ NAMED$/.test(s.kit.scope.msg), [went, s.kit.scope, took]);
    const goes = said.filter((t) => /^SCOPE \d+ OF \d+/.test(t));
    check('all the while it said where it was: reading the screen, looking the window over, then each thing by its number of how many, with how many it had named so far - and then that it was looking again, for what might be left', said[0] === 'SCOPE: READING THE SCREEN' && said.indexOf('SCOPE: LOOKING OVER THE WINDOW') >= 0 && goes.length >= 8 && /^SCOPE 1 OF 10$/.test(goes[0]) && /^SCOPE 10 OF 10, \d+ NAMED$/.test(goes[goes.length - 1]) && /^SCOPE: (LOOKING AGAIN|LAST LOOK), 6 NAMED$/.test(said[said.length - 1]) && said.every((t) => !/WAITS|NO READING/.test(t)), said);
    check('on the ring by the pointer, every time it was looked for - and the ring went where the pointer was taken', ringed >= looks - 3 && !!mid && Math.abs(mid.c[0] - mid.p[0]) <= 1 && Math.abs(mid.c[1] - mid.p[1]) <= 1, [ringed, looks, mid]);
    const ink = (q) => !!q && q[0] === 0x1A && q[1] === 0x1A && q[2] === 0x1A;
    check('the eye sees that ring, in ink - and no camera does, this program\'s own or another\'s: nothing of it is in what the reader reads', !!mid && mid.e.solid === 255 && ink(mid.e.eye) && !!mid.cam.own && !ink(mid.cam.own) && !ink(mid.cam.other), mid && [mid.e.eye, mid.e.solid, mid.cam]);
    hA = await c.sim('/sim/halo');
    check('when it is done it says so by the pointer, in green - and that is all that is left of the ring', s.halo.say === 'SCOPE DONE: 13 NAMED' && s.halo.aside === true && hA.plate.up && !hA.ring.up, [s.halo.say, hA.ring.up, hA.plate.up]);
    check('all the while nothing of the overlay was on the screen', drawn === 0 && looks > 20, [drawn, looks]);
    check('only the pointer moved: nothing was pressed, typed or turned', (await c.sim('/sim/log')).length === 0, await c.sim('/sim/log'));
    const walk = await c.sim('/sim/walk');
    check('it went to nothing outside the window it was asked for in', walk.walk.length > 10 && walk.walk.every((p) => p.x < 600), walk.walk.filter((p) => p.x >= 600));
    check('and is back where it was found', walk.ptr[0] === 300 && walk.ptr[1] === 600, walk.ptr);
    check('it says by the pointer that it is done - with the halo away, and no key taken', s.halo.up === false && s.halo.aside === true && s.halo.say === s.kit.scope.msg && (await halo()).hold === false, [s.halo.aside, s.halo.say]);
    await shot('done');
    check('the overlay is off again, as it was before - and the walk with it', s.overlay.on === false && s.overlay.hover === false && s.overlay.dark === false, [s.overlay.on, s.overlay.hover]);
    check('the legend has every thing whose label came up, by a name a command can write, with the point that clicks it', near(leg(s, 'SELECT_TOOL'), E.ic0) && near(leg(s, 'RECTANGLE'), E.ic1) && near(leg(s, 'TRIANGLE'), E.ic2) && near(leg(s, 'MENU'), E.ic5) && near(leg(s, 'CARD_READER'), E.ic10) && near(leg(s, 'DOWNLOAD'), E.ic11), s.kit.legend.map((e) => e.name + ' ' + e.x + ',' + e.y));
    check('what stands in brackets in a label - the keys that work the thing - is no part of its name, and is kept as what the software says', leg(s, 'RECTANGLE').says === 'Rectangle (R)' && leg(s, 'DOWNLOAD').says === 'Download (Ctrl+S)', [leg(s, 'RECTANGLE'), leg(s, 'DOWNLOAD')]);
    check('a thing that prints its own name is in it by that name', near(leg(s, 'SAVE'), E.save) && leg(s, 'SAVE').kind === 'button' && near(leg(s, 'CANCEL'), E.cancel), [leg(s, 'SAVE'), leg(s, 'CANCEL')]);
    check('a thing with no name is not: the legend does not make names up', s.kit.legend.every((e) => !near(e, E.ic9) && !near(e, E.tick)), s.kit.legend.filter((e) => near(e, E.ic9) || near(e, E.tick)));
    check('nor is anything outside the window', s.kit.legend.length >= 8 && s.kit.legend.every((e) => e.x < 600) && !leg(s, 'ACKNOWLEDGE'), s.kit.legend.filter((e) => e.x >= 600));
    const tri = leg(s, 'TRIANGLE'), sav = leg(s, 'SAVE');
    check('the page has it: the legend is in the box that is copied - name, point, kind - and its button says how many were named', new RegExp(`\\nLEGEND\\n# name, the point that clicks it, what kind of thing it is\\n[^]*\\nTRIANGLE +${tri.x},${tri.y} +\\w+\\n[^]*\\nSAVE +${sav.x},${sav.y} +button\\n`).test(s.kit.text)
      && /^HUELLA r30 · SCREEN 1280x720 · WINDOW "Sim Window" 600x720 AT 0,0\n/.test(s.kit.text) && (await pg.locator('#huKitText').inputValue()) === s.kit.text && /SCOPE DONE: \d+ NAMED/.test(await says('#huScope', /DONE/)), s.kit.text);
    console.log(`        (SCOPE took ${(took / 1000).toFixed(1)} s for ${walk.walk.length} moves of the pointer; ${s.kit.legend.length} named)`);

    /* ------------------------------------------------------------ the halo, over a thing of the legend */
    console.log('\nTHE HALO, OVER A THING OF THE LEGEND');
    await corners(); await up();
    await move(E.ic2.x, E.ic2.y);
    s = await c.until((x) => x.halo.up && x.halo.hub === `TRIANGLE ${tri.x},${tri.y}`, 6000);
    h = await halo();
    check('over a thing of the legend it says which, by its name, and the x,y that clicks it - with a box round the thing', !!s && h.box.up && s.halo.box[0] < E.ic2.x0 && s.halo.box[0] + s.halo.box[2] > E.ic2.x1, s ? [s.halo.hub, s.halo.box] : (await c.state()).halo.hub);
    await shot('legend');

    /* ------------------------------------------------------------ LOCK, against the legend */
    console.log('\nLOCK, AGAINST THE LEGEND');
    await key(VK.K2);
    s = await c.until((x) => x.mode === 'rec' && !x.halo.up, 2000);
    await down(E.ic2.x - 4, E.ic2.y + 3);                             // on the triangle, and not on its very middle
    c.sim(`/sim/down?x=700&y=500&vk=${VK.L}&ms=420`); await sleep(70);
    for (const p of [[760, 520], [820, 560], [900, 560], [960, 520]]) { await move(p[0], p[1]); await sleep(45); }
    await sleep(330);
    c.sim(`/sim/down?x=640&y=620&vk=${VK.L}&ms=260`); await sleep(70); await move(900, 620); await sleep(300);
    await down(E.save.x, E.save.y);
    await down(700, 600, VK.R);
    await key(VK.T); await key(VK.R_); await key(VK.I);
    c.sim(`/sim/down?vk=${VK.CTRL}&ms=300`); await sleep(70); await key(VK.Z, 40); await sleep(250);
    await corners(); await up();
    await key(VK.K2);
    s = await c.until((x) => x.mode === 'idle' && x.halo.menu === 'name', 2000);
    for (const vk of [VK.T, VK.R_, VK.I]) await key(vk, 40);
    await key(VK.ENTER);
    s = await c.until((x) => x.halo.menu === '' && x.kit.routines.length === 1 && x.kit.routines[0].name === 'tri', 2000);
    const lines = s ? s.kit.routines[0].lines : [];
    check('a click that fell on a thing of the legend is a click on that thing, by its name', lines[0] === 'CLICK TRIANGLE' && lines[3] === 'CLICK SAVE', lines);
    check('a stroke that bends is kept as it was drawn: its two ends, and the points where it turns', /^DRAG 700,500 (\d+,\d+ ){1,6}960,520$/.test(lines[1]) && lines[1].split(' ').length >= 4, lines[1]);
    check('a straight one is its two ends', lines[2] === 'DRAG 640,620 900,620', lines[2]);
    check('a click on nothing the legend has is a click on that point; the right button is the right button', lines[4] === 'RCLICK 700,600', lines[4]);
    check('what was typed is typed, and a key pressed under Ctrl is that key', lines[5] === 'TYPE "tri"' && lines[6] === 'KEY CTRL+Z' && lines.length === 7, lines);
    check('the macro has none of it', s.steps.length === 0, s && s.steps);
    check('the box that is copied has the routine under the legend, in the same form', s.kit.text.endsWith(`\nROUTINE "tri"\n${lines.join('\n')}\nEND\n`), s.kit.text.slice(-200));
    await key(VK.ESC); await gone();

    /* ------------------------------------------------------------ LOAD */
    console.log('\nLOAD');
    const lists0 = s.kit.lists.length;
    await pg.locator('#huLoadText').fill(s.kit.text);
    await pg.locator('#huLoad').click();
    s = await c.until((x) => x.kit.lists.length === lists0 + 1, 3000);
    check('the block that was copied reads back as it is: its legend is passed over, and its routine is a list', !!s && s.kit.lists[lists0].name === 'tri' && s.kit.lists[lists0].lines.join('|') === lines.join('|') && /^LOADED "tri": 7 COMMANDS$/.test(s.kit.load.msg), s ? s.kit.lists : (await c.state()).kit.load);
    const head = s ? s.kit.text.split('\nLEGEND\n')[0] : '', headLines = head.split('\n').filter((l) => l !== '');
    check('under its first line the block says how a list is written - LIST and END round it, every command there is, PACE and DO - and each such line begins with a #, so that the block reads back as it did',
      headLines.length === 6 && headLines.slice(1).every((l) => l.startsWith('# ')) && /^# a list for SEND is written like this: LIST "a name for it", then one command to a line, then END\. One list may follow another\.$/.test(headLines[1])
      && ['CLICK name', 'CLICK x,y', 'RCLICK', 'MCLICK', 'DCLICK', 'DRAG x,y x,y ...', 'MOVE x,y', 'TYPE "text"', 'KEY ENTER', 'KEY CTRL+Z', 'WHEEL x,y notches', 'WAIT ms', 'PACE ms', 'DO "the name of a routine below"', 'spelled as the legend has it', 'sent blind'].every((w) => head.includes(w)), headLines);
    check('the page lists it, with SEND, and its box is empty again', /LIST/.test(await says('#huLists', /LIST/)) && (await pg.locator('#huLists .hu-name').first().inputValue()) === 'tri' && (await pg.locator('#huLoadText').inputValue()) === '' && /LOADED "tri"/.test(await says('#huLoad', /LOADED/)), await says('#huLists', /./));
    const sun = ['Here is the list you asked for:', '', '```', 'ROUTINE "sunset"', 'click triangle   # the sun', '1. DRAG (640, 620) -> (900, 620) -> (900, 660)', 'SHIFT+DRAG 700,500 760,500', 'CLICK Save (101, 367)', 'DCLICK 800,450', 'TYPE "dusk, #1"', 'KEY CTRL+Z x2',
      'WHEEL 800,450 -3', 'WAIT 300', 'MOVE 640,360', 'END', '```', '', 'Let me know if you want the colours changed.'].join('\n');
    await clip(sun);
    await corners(); await up();
    await key(VK.K3);
    s = await c.until((x) => x.kit.lists.length === lists0 + 2, 3000);
    const got = s ? s.kit.lists[lists0 + 1] : null;
    check('3 on the halo: what is on the clipboard is taken in - the words a chat puts round its list are let be, and so are its marks', !!got && got.name === 'sunset' && got.n === 10 && s.halo.up === true && /^LOADED "SUNSET": 10 COMMANDS$/.test(s.halo.hub), s ? [got, s.halo.hub] : (await c.state()).kit.load);
    check('each line is read with some give: small letters, a number before it, brackets and arrows round its points, a remark after it', !!got && got.lines[0] === 'CLICK TRIANGLE' && got.lines[1] === 'DRAG 640,620 900,620 900,660' && got.lines[2] === 'SHIFT+DRAG 700,500 760,500' && got.lines[3] === 'CLICK SAVE'
      && got.lines[4] === 'DCLICK 800,450' && got.lines[5] === 'TYPE "dusk, #1"' && got.lines[6] === 'KEY CTRL+Z x2' && got.lines[7] === 'WHEEL 800,450 -3' && got.lines[8] === 'WAIT 300' && got.lines[9] === 'MOVE 640,360', got && got.lines);
    await clip('CLICK TRIANGLE\nCLICK SUN\nDRAG 1,2\nFLY 3,4\nCLICK 5000,20\nKEY F5\nTYPE\n');
    await key(VK.K3);
    s = await c.until((x) => /NOTHING LOADED/.test(x.kit.load.msg), 3000);
    check('one line that cannot be read keeps the whole list out', !!s && s.kit.lists.length === lists0 + 2 && /^NOTHING LOADED: 6 LINES COULD NOT BE READ$/.test(s.halo.hub), s && [s.kit.lists.length, s.halo.hub]);
    check('and each such line is said, with its number and why', !!s && s.kit.load.errs.join('|') === ['LINE 2: THE LEGEND HAS NOTHING CALLED SUN', 'LINE 3: DRAG WANTS TWO POINTS OR MORE', 'LINE 4: "FLY" IS NOT A COMMAND', 'LINE 5: 5000,20 IS OFF THE SCREEN, WHICH IS 1280x720',
      'LINE 6: F1 TO F11 STOP A RUN: THEY CANNOT BE SENT', 'LINE 7: TYPE WANTS WHAT IS TO BE TYPED'].join('|') && /LINE 2: THE LEGEND HAS NOTHING CALLED SUN/.test(await says('#huLoadErr', /LINE 2/)), s && s.kit.load.errs);
    // A legend is read off a screen, and now and then a letter of a name is read wrong; and a chat now and then spells a
    // name its own way. Neither is read - a list is sent blind, and a click on the nearest thing is not the click that was
    // asked for - but since r30 the name the legend does have is said, where one is near and no other is as near.
    await clip('CLICK TRIANGEL\nCLICK SAVVE 5,5\nRCLICK savve\nCLICK SUN\nCLICK SAV\n');
    await key(VK.K3);
    s = await c.until((x) => /TRIANGEL/.test(x.kit.load.errs.join()), 3000);
    check('a name the legend has not, a letter or two from one it has: the line is still not read, and the name the legend has is said - where none is near, nothing is', !!s && s.kit.lists.length === lists0 + 2
      && s.kit.load.errs.join('|') === ['LINE 1: THE LEGEND HAS NOTHING CALLED TRIANGEL - THE NEAREST IT HAS IS TRIANGLE', 'LINE 3: THE LEGEND HAS NOTHING CALLED SAVVE - THE NEAREST IT HAS IS SAVE', 'LINE 4: THE LEGEND HAS NOTHING CALLED SUN', 'LINE 5: THE LEGEND HAS NOTHING CALLED SAV - THE NEAREST IT HAS IS SAVE'].join('|')
      && /LINE 1: THE LEGEND HAS NOTHING CALLED TRIANGEL - THE NEAREST IT HAS IS TRIANGLE/.test(await says('#huLoadErr', /TRIANGEL/)), s && s.kit.load.errs);
    await clip('');
    await key(VK.K3);
    s = await c.until((x) => /NOTHING ON THE CLIPBOARD/.test(x.halo.hub), 2000);
    check('an empty clipboard: the halo says there is nothing to load, and stays', !!s && s.halo.up === true, (await c.state()).halo.hub);

    /* ------------------------------------------------------------ SEND */
    console.log('\nSEND');
    await c.sim('/sim/log?clear=1');
    await key(VK.K4);
    s = await c.until((x) => x.halo.menu === 'send' && x.halo.keys.length === 3, 2000);
    check('4: the lists a chat wrote come first, the newest of them first, and the routines after - a list in green', !!s && s.halo.keys.map((k) => k.k + ' ' + k.label + '/' + (k.tone || '')).join() === '1 sunset/on,2 tri/on,3 tri/', s && s.halo.keys);
    await key(VK.K1, 100);
    let midway = await c.until((x) => x.mode === 'play' && x.kit.send.on && x.kit.send.i >= 8, 5000, 15);
    check('1: the list is being sent - the camera is off, there is no bar on the screen, and the page says where it is', !!midway && midway.camera === 'off' && midway.bar.rect.join() === '0,0,0,0' && midway.kit.send.name === 'sunset' && midway.kit.send.n === 10 && midway.halo.up === false, midway && [midway.camera, midway.bar.rect, midway.kit.send]);
    s = await c.until((x) => x.mode === 'idle' && x.last.state === 'done', 8000);
    let did = await hands();
    check('the hands did what each line says, in order: the click on the thing of the legend, at its point', did[0] === `press left ${tri.x},${tri.y}` && did[1] === `let go left ${tri.x},${tri.y}`, did.slice(0, 2));
    check('the drag through its three points, the button down at the first and up at the last', did[2] === 'press left 640,620' && did[3] === 'let go left 900,660', did.slice(2, 4));
    check('Shift down round the drag that asks for it, and up again', did.slice(4, 8).join('|') === 'down SHIFT|press left 700,500|let go left 760,500|up SHIFT', did.slice(4, 8));
    check('the click on Save at the point the legend has for it, and the double click as two presses', did.slice(8, 14).join('|') === `press left ${sav.x},${sav.y}|let go left ${sav.x},${sav.y}|press left 800,450|let go left 800,450|press left 800,450|let go left 800,450`, did.slice(8, 14));
    check('the print typed letter by letter, the key under Ctrl twice, the wheel three notches down over its point', did.slice(14, 22).join('') === 'char dchar uchar schar kchar ,char  char #char 1' && did.slice(22, 28).join('|') === 'down CTRL|down Z|up Z|down Z|up Z|up CTRL'
      && did.slice(28).join('|') === 'wheel 800,450 -120|wheel 800,450 -120|wheel 800,450 -120', did.slice(14));
    check('and the pointer left where the last line put it', (await c.sim('/sim/walk')).ptr.join() === '640,360');
    const secs = s ? +(/IN ([\d.]+) S$/.exec(s.last.msg) || [])[1] : 99;
    check('ten commands, one of them a wait of a third of a second, in under two seconds - and the halo says so by the pointer', !!s && /^SENT "sunset": 10 COMMANDS IN [\d.]+ S$/.test(s.last.msg) && secs < 2 && /^SENT "SUNSET"/.test(s.halo.say), s && s.last);
    check('nothing was read for it, and the page ran none of it', s.play.at.text === '' && s.play.heard.user === 0 && s.refused === 0, s && [s.play, s.refused]);
    await clip('CLICK 800,450\nCLICK 800,450\nCLICK 300,650\nCLICK 800,450\n');
    await corners(); await up();
    await key(VK.K3); await c.until((x) => /^LOADED/.test(x.halo.hub), 2000);
    await c.sim('/sim/log?clear=1');
    await key(VK.K4); await c.until((x) => x.halo.menu === 'send', 2000);
    const t1 = Date.now();
    await key(VK.K1, 100);
    s = await c.until((x) => x.mode === 'idle' && x.last.state === 'done', 8000);
    did = await hands();
    check('two clicks on one spot are two clicks: the second waits until Windows will not take the pair for a double click', !!s && did.length === 8 && Date.now() - t1 >= 500 && +(/IN ([\d.]+) S$/.exec(s.last.msg) || [])[1] >= 0.5, [did.length, Date.now() - t1, s && s.last.msg]);
    // The keys wait for the mouse, and the mouse waits for nothing: a key of the hands' - one of its own, a letter, the
    // Shift a drag is made under - goes down only when the pointer has been where it is for a moment.
    await clip('CLICK 300,650\nCLICK 340,650\nKEY CTRL+Z\nSHIFT+DRAG 640,620 900,620\nTYPE "a"\n');
    await corners(); await up();
    await key(VK.K3); await c.until((x) => /^LOADED/.test(x.halo.hub), 2000);
    await c.sim('/sim/log?clear=1'); await c.sim('/sim/walk?clear=1');
    await key(VK.K4); await c.until((x) => x.halo.menu === 'send', 2000);
    await key(VK.K1, 100);
    s = await c.until((x) => x.mode === 'idle' && x.last.state === 'done', 8000);
    const timed = await c.sim('/sim/log?t=1'), put = (await c.sim('/sim/walk')).walk;
    const tOf = (f) => (timed.find(f) || {}).t, pOf = (x, y) => (put.find((q) => q.x === x && q.y === y) || {}).t;
    const gap = {
      clicks: tOf((e) => e.press === true && e.x === 340) - tOf((e) => e.press === false && e.x === 300),
      key: tOf((e) => e.key === 'CTRL' && e.down) - pOf(340, 650),
      held: tOf((e) => e.key === 'SHIFT' && e.down) - pOf(640, 620),
      press: tOf((e) => e.press === true && e.x === 640) - tOf((e) => e.key === 'SHIFT' && e.down),
      letter: tOf((e) => e.char === 'a') - tOf((e) => e.press === false && e.x === 900),
    };
    check('the keys wait for the mouse: a key pressed after a click, the Shift a drag is made under and a letter typed after it each go down only when the pointer has been where it is for a moment - and Shift before the button', !!s && gap.key >= 78 && gap.held >= 78 && gap.press >= 0 && gap.letter >= 78, gap);
    check('and the mouse waits for nothing: the second of two clicks follows the first at once', gap.clicks >= 0 && gap.clicks < 70, gap);
    await clip('ROUTINE "long"\nCLICK 300,650\nWAIT 6000\nCLICK 310,650\nEND\n');
    await corners(); await up();
    await key(VK.K3); await c.until((x) => /^LOADED "LONG"/.test(x.halo.hub), 2000);
    await c.sim('/sim/log?clear=1');
    await key(VK.K4); await c.until((x) => x.halo.menu === 'send', 2000);
    await key(VK.K1, 100);
    await c.until((x) => x.mode === 'play' && x.kit.send.i === 1, 3000, 15);
    await corners(); await sleep(150);
    check('a corner while a list is being sent asks for nothing', (await c.state()).halo.up === false);
    await key(VK.ESC);
    s = await c.until((x) => x.mode === 'idle', 2000);
    await sleep(200); s = await c.state(); did = await hands();
    check('Esc stops it where it is: what came after is not done, and it says how far it got', s.last.ok === false && /^stopped with Esc AT COMMAND 2 OF 3$/.test(s.last.msg) && did.length === 2, [s.last, did]);
    await c.api('/api/set?play=1000', null);
    await c.sim('/sim/log?clear=1');
    const t2 = Date.now();
    await pg.locator('#huLists .hu-send').first().click();
    s = await c.until((x) => x.mode === 'play' && x.kit.send.on, 2000);
    let bar = null;
    for (const end = Date.now() + 800; Date.now() < end && !(bar && bar.up && bar.line === 'PUT THE RIGHT WINDOW IN FRONT'); await sleep(20)) bar = await c.sim('/sim/bar');
    check('SEND on the page: after the wait set for a run - and for that wait the bar says to put the right window in front', !!s && !!bar && bar.up && bar.line === 'PUT THE RIGHT WINDOW IN FRONT' && /^STARTS IN \d$/.test(bar.tag), bar);
    await c.until((x) => x.kit.send.i === 1, 4000, 15);
    const waited = Date.now() - t2;
    await key(VK.F5);
    s = await c.until((x) => x.mode === 'idle', 2000);
    check('it began when the wait was over, and a key of the row stops it as it stops any run', waited >= 1000 && !!s && /^stopped with F5/.test(s.last.msg) && (await hands()).length === 2, [waited, s && s.last]);
    await c.api('/api/set?play=0', null);
    await c.sim('/sim/app?clear=1');

    /* ------------------------------------------------------------ a paste as the block says to write one */
    console.log('\nA PASTE AS THE BLOCK SAYS TO WRITE ONE');
    // What the block says of the form of a list since r30 - LIST and END round it, one list after another, PACE, DO, the
    // wheel pressed down, a remark on a line of its own - has been so since r28, and nothing here had asked for it.
    const nL = (await c.state()).kit.lists.length, triLines = (await c.state()).kit.routines[0].lines;
    await clip(['LIST "one"', '# the wheel pressed down, a click, and then what was shown', 'PACE 150', 'MCLICK 320,650', 'CLICK 300,650', 'DO "tri"', 'END', '', 'LIST "two"', 'CTRL+CLICK SAVE', 'END'].join('\n'));
    await corners(); await up();
    await key(VK.K3);
    s = await c.until((x) => x.kit.lists.length === nL + 2, 3000);
    const one = s ? s.kit.lists[nL] : { lines: [] }, two = s ? s.kit.lists[nL + 1] : { lines: [] };
    check('two lists in one paste, each between LIST and END: both are taken in, each under its name, and the halo says how much that was', !!s && one.name === 'one' && two.name === 'two' && s.halo.hub === `LOADED 2 LISTS: ${3 + triLines.length + 1} COMMANDS`, s ? [one.name, two.name, s.halo.hub] : (await c.state()).kit.load);
    check('DO is every command of the routine it names, there; PACE is a command like another; a line that begins with # is passed over; a key held for a click is kept', one.lines.join('|') === ['PACE 150', 'MCLICK 320,650', 'CLICK 300,650'].concat(triLines).join('|') && two.lines.join('|') === 'CTRL+CLICK SAVE', [one.lines, two.lines]);
    await c.sim('/sim/log?clear=1');
    await key(VK.K4); await c.until((x) => x.halo.menu === 'send', 2000);
    await key(VK.K2, 100);                                            // the newest list is under 1; this is the one before it
    s = await c.until((x) => x.mode === 'idle' && x.last.state === 'done' && /"one"/.test(x.last.msg), 12000);
    const paced = await c.sim('/sim/log?t=1'), tWheel = (paced.find((e) => e.press === false && e.button === 'middle') || {}).t, tNext = (paced.find((e) => e.press === true && e.button === 'left' && e.x === 300 && e.y === 650) || {}).t;
    check('sent: the wheel is pressed down where MCLICK says, and after PACE each command waits that long for the one before it', !!s && paced.some((e) => e.press === true && e.button === 'middle' && e.x === 320 && e.y === 650) && tNext - tWheel >= 140 && tNext - tWheel < 600, [s && s.last.msg, tWheel, tNext]);
    await c.sim('/sim/app?clear=1');

    /* ------------------------------------------------------------ on the page */
    console.log('\nA NAME CHANGED, AND A LIST THROWN AWAY');
    await sleep(2600);                                               // the bar that said how the run ended is gone
    const n0 = (await c.state()).kit.lists.length;
    await pg.locator('#huRoutines .hu-name').fill('triangle and a stroke');
    await pg.locator('#huRoutines .hu-name').blur();
    s = await c.until((x) => x.kit.routines[0].name === 'triangle and a stroke', 2000);
    check('a routine is given another name on the page: the box that is copied has it', !!s && /\nROUTINE "triangle and a stroke"\n/.test(s.kit.text), s && s.kit.routines[0].name);
    await pg.locator('#huLists .hu-drop').first().click();
    await sleep(200);
    check('THROW AWAY, tapped once, asks to be tapped again', (await c.state()).kit.lists.length === n0 && /TAP AGAIN/.test(await says('#huLists .hu-drop', /TAP AGAIN/)));
    await pg.locator('#huLists .hu-drop').first().click();
    s = await c.until((x) => x.kit.lists.length === n0 - 1, 2000);
    const kept = JSON.parse(L.fs.readFileSync(L.path.join(L.WORK, 'huella-kit.json'), 'utf8'));
    check('tapped twice, the list is gone - from the page, and from the file the legend, the routines and the lists are kept in', !!s && kept.lists.length === n0 - 1 && kept.routines.length === 1 && kept.legend.length === s.kit.legend.length, [kept.lists.length, kept.routines.length]);

    /* ------------------------------------------------------------ LOCK, with a hand that does not stop */
    console.log('\nLOCK, WITH A HAND THAT DOES NOT STOP WHEN IT LETS GO');
    // Up to r29 a press, and the letting go of it, were put where the pointer was at the look that found the button
    // changed. The ears look every four thousandths of a second, when nothing holds them up; a hand that lets go at the
    // end of a quick stroke is by then on its way to the next thing. A stroke came out short of where it ended, or
    // past it; a click on a thing, made in passing, could come out as a drag away from it. Since r30 the place is the
    // one the hook heard - it is told of a button the moment it changes, and where. Here the stand-in's pointer is
    // somewhere else the moment a button comes up (then=x,y), or has gone on before the ears know of a press (late=,
    // and a move meanwhile); and at the end the stand-in is a Windows whose hook says nothing, as r29 had it.
    const r0 = (await c.state()).kit.routines.length, sp0 = (await c.state()).spots;
    await corners(); await up();
    await key(VK.K2);
    s = await c.until((x) => x.mode === 'rec' && !x.halo.up, 2000);
    await c.sim(`/sim/down?x=${E.ic2.x}&y=${E.ic2.y}&vk=${VK.L}&ms=60&then=1100,650`); await sleep(260);    // a click on the triangle, the hand off across the screen as it lets go
    c.sim(`/sim/down?x=700&y=500&vk=${VK.L}&ms=420&then=300,60`); await sleep(70);                        // a stroke that bends, the hand gone up to the tools the moment it ends
    for (const p of [[760, 520], [820, 560], [900, 560], [960, 520]]) { await move(p[0], p[1]); await sleep(45); }
    await sleep(430);
    c.sim(`/sim/down?x=640&y=620&vk=${VK.L}&ms=260&then=700,620`); await sleep(70); await move(900, 620); await sleep(400);   // a straight one, the hand gone back along it
    c.sim(`/sim/down?x=640&y=660&vk=${VK.L}&ms=400&late=150`); await sleep(50); await move(900, 660); await sleep(560);       // a press the ears know of late: the stroke is under way by then
    const sp1 = (await c.state()).spots;
    await c.sim('/sim/ear?off=1');                                                                        // a Windows whose hook says nothing of the buttons
    c.sim(`/sim/down?x=640&y=560&vk=${VK.L}&ms=260&then=700,560`); await sleep(70); await move(900, 560); await sleep(400);
    const sp2 = (await c.state()).spots, saidOf = await says('#huSpots', /put where the pointer had got to/);
    await c.sim('/sim/ear?off=0');
    await corners(); await up();
    await key(VK.K2);
    s = await c.until((x) => x.mode === 'idle' && x.halo.menu === 'name', 2000);
    for (const vk of [VK.A, VK.I, VK.R_]) await key(vk, 40);
    await key(VK.ENTER);
    s = await c.until((x) => x.halo.menu === '' && x.kit.routines.length === r0 + 1 && x.kit.routines.some((r) => r.name === 'air'), 2000);
    const air = s ? s.kit.routines.find((r) => r.name === 'air').lines : [];
    check('a click made in passing is a click on the thing it was made on - not a drag to where the hand went next', air[0] === 'CLICK TRIANGLE', air);
    check('a stroke ends where the button came up: its last point is that one, and no point of it is where the hand went afterwards', /^DRAG 700,500 (\d+,\d+ ){1,6}960,520$/.test(air[1] || '') && (air[1] || '').split(' ').slice(1).every((p) => +p.split(',')[1] >= 480), air[1]);
    check('a straight stroke is still its two ends, with the hand gone back along it', air[2] === 'DRAG 640,620 900,620', air[2]);
    check('a stroke begins where the button went down, though the ears knew of the press only when the pointer had gone on', air[3] === 'DRAG 640,660 900,660', air[3]);
    check('each of those eight - four presses, four lettings go - was placed by what the hook heard, and none by where the pointer had got to', !!sp0 && !!sp1 && sp1.heard - sp0.heard === 8 && sp1.late === sp0.late, [sp0, sp1]);
    check('where the hook says nothing the stroke is put as r29 put it, by the pointer - here, past its end and back - and the program says that it was', air[4] === 'DRAG 640,560 900,560 700,560' && air.length === 5 && !!sp2 && sp2.late - sp1.late === 2 && sp2.heard === sp1.heard
      && new RegExp('^Since the program was started, ' + (sp2 ? sp2.late : '') + ' press(es)? of the mouse, or letting(s)? go( of one)?, (was|were) put where the pointer had got to when the program looked, and ' + (sp2 ? sp2.heard : '') + ' where the button was heard\\.').test(saidOf), [air[4], sp1, sp2, saidOf]);
    await key(VK.ESC); await gone();

    /* ------------------------------------------------------------ SCOPE, stopped */
    console.log('\nSCOPE, STOPPED - AND FROM THE PAGE');
    const before = s.kit.legend.length;
    await c.sim('/sim/title?t=' + enc('HUELLA r30 - the page'));     // this program's own page is the window in front
    await corners(); await up();
    await key(VK.K1);
    s = await c.until((x) => /^PUT THE POINTER IN THE WINDOW TO LOOK OVER, THEN 1$/.test(x.halo.hub), 2000);
    check('1 with the pointer still in the corner the halo was asked for from, and this program\'s own page in front: there is no saying which window is meant, and the halo says what to do', !!s && s.halo.up === true && !s.kit.scope.on, (await c.state()).halo.hub);
    await c.sim('/sim/title?t=' + enc('Sim Window'));
    await key(VK.K1);
    s = await c.until((x) => x.kit.scope.on && x.kit.scope.walk === 'go', 9000);
    check('with a program in front, 1 in that corner looks over the window in front - and goes round afresh: what showed nothing the last time is tried once more', !!s && s.kit.scope.of >= 1 && s.kit.scope.win.join() === '0,0,600,720' && s.kit.scope.title === 'Sim Window', s && s.kit.scope);
    await corners();
    s = await up();
    s = await c.until((x) => x.halo.up && x.halo.keys.length === 4 && x.halo.keys[0].label === 'STOP SCOPE', 2000);
    check('a corner while it is on: the halo is up, 1 would stop it - and over its ring it says that SCOPE waits for it', !!s && s.halo.keys[0].tone === 'on' && s.kit.scope.on && /^SCOPE WAITS WHILE THE HALO IS UP: 1 STOPS IT$/.test((await c.until((x) => /WAITS/.test(x.halo.hub), 1500) || s).halo.hub), s && [s.halo.keys, s.halo.hub]);
    await key(VK.K1);
    s = await c.until((x) => !x.kit.scope.on, 2000);
    check('1: stopped - what had a name by then is the legend, and the halo says so and stays', !!s && /^SCOPE STOPPED: \d+ NAMED$/.test(s.kit.scope.msg) && s.kit.legend.length === before && s.halo.up === true && s.halo.hub === s.kit.scope.msg && s.overlay.on === false, s && [s.kit.scope.msg, s.kit.legend.length, s.halo.hub]);
    await key(VK.ESC); await gone();
    // From the page nothing waits any more: what is asked for there begins at once, with whatever is in front.
    check('nothing on the page sets a wait, and none is set: RECORD and PLAY say they start at once', (await c.state()).wait.rec === 0 && (await c.state()).wait.play === 0 && (await pg.locator('#huRecLess').count()) === 0 && (await pg.locator('#huPlayMore').count()) === 0 && /STARTS AT ONCE/.test(await says('#huRec', /STARTS/)) && /STARTS AT ONCE/.test(await says('#huPlay', /STARTS/)), [(await c.state()).wait, await says('#huRec', /./)]);
    const tP = Date.now();
    await pg.locator('#huScope').click();
    s = await c.until((x) => x.kit.scope.on, 2000, 15);
    check('SCOPE on the page: it begins at once, over the window that is in front', !!s && Date.now() - tP < 600 && !s.kit.scope.arming && s.kit.scope.win.join() === '0,0,600,720', s && [Date.now() - tP, s.kit.scope]);
    await pg.locator('#huScope').click();
    s = await c.until((x) => !x.kit.scope.on && !x.kit.scope.arming, 2000);
    check('pressed again at once, it is stopped before it has read the screen with the pointer aside: it says so, and the legend is as it was', !!s && s.kit.scope.msg === 'SCOPE STOPPED TOO SOON: THE LEGEND IS AS IT WAS' && s.kit.legend.length === before && near(leg(s, 'SAVE'), E.save) && s.overlay.on === false, s && [s.kit.scope.msg, s.kit.legend.length]);
    await c.sim('/sim/title?t=' + enc('HUELLA r30 - the page'));     // this program's own page is the window in front, and stands on the screen that would be read
    await pg.locator('#huScope').click();
    await sleep(500);
    s = await c.state();
    check('with this program\'s own page in front, on the screen that would be read, SCOPE is not begun from the page - and says why, and where to ask', !s.kit.scope.on && !s.kit.scope.arming && /^NOT BEGUN: THIS PAGE IS ON THE SCREEN TO BE READ\. ASK ON THE HALO/.test(s.kit.scope.msg) && /NOT BEGUN/.test(await says('#huScope', /NOT BEGUN/)) && s.overlay.on === false, s.kit.scope);
    await c.sim('/sim/title?t=' + enc('Sim Window'));
    await c.api('/api/scope?on=1&delay=1000', null);
    s = await c.until((x) => x.kit.scope.arming, 2000);
    check('where whoever asks wants a wait all the same, it begins after it', !!s && !s.kit.scope.on && /STARTS IN A MOMENT/.test(await says('#huScope', /MOMENT/)) && !!(await c.until((x) => x.kit.scope.on, 3000)), s && s.kit.scope);
    await key(VK.F5);
    await c.until((x) => !x.kit.scope.on, 2000);

    /* ------------------------------------------------------------ SCOPE, with a label in the way */
    console.log('\nSCOPE, WITH A LABEL IN THE WAY');
    // A hand leaves the pointer on a thing as often as not, and that thing's label then lies over what stands next to
    // it: here Save, whose label covers the print of Save and of Cancel. SCOPE is to put the pointer aside before it
    // goes by anything it reads, keep it aside until the legend is made, and put it back only then: so Save and Cancel
    // are in the legend, the label's own print is no thing, and the pointer ends on the button it was found on. Once
    // with things to go round, and once with none - every thing has a name the software gives it, and the walk never
    // moves the pointer.
    T_.saves = await tipOf('saves', ['Save your changes']);
    const labelAt = [80, 352], labelBox = [80, 352, 80 + 130, 352 + 29];
    const tipsK = [rc(E.ic0, { Png: T_.select }), rc(E.ic1, { Png: T_.rect }), rc(E.ic2, { Png: T_.tri }), rc(E.ic5, { Png: T_.menu }), rc(E.ic10, { Png: T_.card }), rc(E.ic11, { Png: T_.down }), rc(E.save, { Png: T_.saves, At: labelAt, Dull: true })];
    await fetch(c.base + '/sim/tips', { method: 'POST', body: JSON.stringify(tipsK) });
    await c.sim('/sim/names?forget=1');
    const labelUp = async () => { await c.sim('/sim/overlay?png=' + enc(L.path.join(L.WORK, 'shots', 'kit-label.png'))); const t = await c.sim('/sim/tips'); return t.up === 6 && t.at[0] === labelAt[0] && t.at[1] === labelAt[1]; };
    const inLabel = (e) => e.x >= labelBox[0] && e.x < labelBox[2] && e.y >= labelBox[1] && e.y < labelBox[3];
    const scopeFrom = async (px, py) => {
      await move(640, 360); await sleep(300);
      await corners(); await up();
      await move(px, py); await sleep(900);                          // at rest there long enough for a label to have come up
      const lit = await labelUp();
      await c.sim('/sim/log?clear=1'); await c.sim('/sim/walk?clear=1');
      const t = Date.now();
      await key(VK.K1);
      let x = await c.until((x) => x.kit.scope.on, 2000, 15), went = false;
      const said = [];
      for (const end = Date.now() + 90000; x && Date.now() < end; await sleep(40)) { x = await c.state(); went = went || x.kit.scope.walk === 'go'; if (!x.kit.scope.on) break; if (said[said.length - 1] !== x.kit.scope.says) said.push(x.kit.scope.says); }
      return { s: x, went, lit, said, ms: Date.now() - t, walk: await c.sim('/sim/walk'), log: await c.sim('/sim/log') };
    };
    const onThing = (p) => tipsK.some((t) => p.x >= t.X - 4 && p.x < t.X + t.W + 4 && p.y >= t.Y - 4 && p.y < t.Y + t.H + 4);
    const names0 = ['SELECT_TOOL', 'RECTANGLE', 'TRIANGLE', 'MENU', 'CARD_READER', 'DOWNLOAD'];
    let r = await scopeFrom(E.save.x, E.save.y);
    s = r.s;
    check('SCOPE asked for with the pointer on a thing, and that thing\'s label up over the print of two buttons: it goes round, ends of itself - and says the legend came out as it was, which with a label in the way it would not have', r.lit && r.went && !!s && s.kit.scope.msg === 'SCOPE: NOTHING NEW - ' + before + ' NAMED, AS BEFORE', [r.lit, r.went, s && s.kit.scope.msg]);
    check('the first thing it does with the pointer is put it aside, where it lies on nothing', r.walk.walk.length > 3 && !onThing(r.walk.walk[0]) && r.walk.walk[0].x < 600, r.walk.walk.slice(0, 2));
    check('what stood under the label is in the legend: Save and Cancel, each with the point that clicks it', near(leg(s, 'SAVE'), E.save) && near(leg(s, 'CANCEL'), E.cancel), s.kit.legend.map((e) => e.name + ' ' + e.x + ',' + e.y));
    check('and the label\'s own print is no thing of the legend', !leg(s, 'SAVE_YOUR_CHANGES') && s.kit.legend.filter(inLabel).every((e) => e.name === 'SAVE' || e.name === 'CANCEL'), s.kit.legend.filter((e) => /YOUR/.test(e.name) || inLabel(e)));
    check('the rest of the legend is what it was with no label in the way, and nothing was pressed for it', names0.every((k) => !!leg(s, k)) && s.kit.legend.length === before && r.log.length === 0, [s.kit.legend.length, before, r.log]);
    check('only then is the pointer put back on the thing it was found on', r.walk.ptr[0] === E.save.x && r.walk.ptr[1] === E.save.y && s.overlay.on === false, r.walk.ptr);
    await labelUp(); await sleep(700);                               // with the camera off the stand-in only looks at its pointer when asked for a picture: once to see it there, once to see it still there
    check('where its label comes up again - over a legend that is already made', await labelUp() && near(leg(await c.state(), 'SAVE'), E.save), await c.sim('/sim/tips'));
    // a key touched while it goes: the walk stops and waits, as for any touch - and no hand has moved the mouse
    await c.sim('/sim/names?forget=1');
    await move(640, 360); await sleep(300);
    await corners(); await up();
    await move(E.save.x, E.save.y); await sleep(900);
    await c.sim('/sim/walk?clear=1');
    await key(VK.K1);
    // (On the sixth thing, which has no label and is rested on for two seconds - and not in the first moments there:
    // for a quarter of a second after a move of its own, what is done at the keys is taken for that move. A key
    // tapped just then goes unnoticed, as it did in r28; the mouse moved, or a button, never does.)
    s = await c.until((x) => x.kit.scope.on && x.kit.scope.walk === 'go' && x.kit.scope.at >= 5, 30000);
    await sleep(700);
    const midK = (await c.sim('/sim/walk')).ptr;
    await key(VK.A);
    const paused = await c.until((x) => x.kit.scope.on && x.kit.scope.walk === "hand", 1500, 20);
    for (const end = Date.now() + 90000; Date.now() < end; await sleep(100)) { s = await c.state(); if (!s.kit.scope.on) break; }
    const endK = (await c.sim('/sim/walk')).ptr;
    check('a key touched while SCOPE goes round stops the walk until the keys are let be, and then it goes on to its end: the legend is whole', !!paused && s.kit.scope.msg === 'SCOPE: NOTHING NEW - ' + before + ' NAMED, AS BEFORE' && names0.every((k) => !!leg(s, k)) && near(leg(s, 'SAVE'), E.save) && near(leg(s, 'CANCEL'), E.cancel) && s.kit.legend.length === before, [!!paused, s.kit.scope.msg, s.kit.legend.length, before]);
    check('and no hand has moved the mouse: the pointer is put back where it was found before the key, not where the key found it - on a tool of the row', Math.abs(midK[1] - 84) <= 4 && midK[0] > 20 && midK[0] < 400 && endK[0] === E.save.x && endK[1] === E.save.y, [midK, endK]);
    // every thing that prints nothing has a name of the software's own: there is nothing to go round
    const toolsK = ['ic0', 'ic1', 'ic2', 'ic5', 'ic10', 'ic11'];
    await fetch(c.base + '/sim/names', { method: 'POST', body: JSON.stringify(Array.from({ length: 12 }, (_, i) => rc(E['ic' + i], { Name: 'Tool ' + String.fromCharCode(65 + i), Role: 43 })).concat([rc(E.tick, { Name: 'Keep signed in', Role: 44 })])) });
    await c.sim('/sim/names?forget=1');
    r = await scopeFrom(E.save.x, E.save.y);
    s = r.s;
    check('with a name from the software for every thing there is nothing to go round: the pointer is put aside all the same, once, and put back', r.lit && !r.went && !!s && /^SCOPE DONE: \d+ NAMED$/.test(s.kit.scope.msg) && r.walk.walk.length === 2 && !onThing(r.walk.walk[0]) && r.walk.ptr[0] === E.save.x && r.walk.ptr[1] === E.save.y && r.log.length === 0, [r.lit, r.went, s && s.kit.scope.msg, r.walk]);
    check('and the legend is of the screen as it stands without the label: Save and Cancel, the tools by the software\'s names, and no label', near(leg(s, 'SAVE'), E.save) && near(leg(s, 'CANCEL'), E.cancel) && near(leg(s, 'KEEP_SIGNED_IN'), E.tick) && toolsK.every((k) => near(leg(s, 'TOOL_' + String.fromCharCode(65 + +k.slice(2))), E[k])) && !leg(s, 'SAVE_YOUR_CHANGES'), s.kit.legend.map((e) => e.name + ' ' + e.x + ',' + e.y));
    // with the pointer where nothing stands by it, it is not moved at all
    const n2 = s.kit.legend.length;
    r = await scopeFrom(480, 600);
    check('found where nothing stands by it, the pointer is not moved at all', !r.lit && !r.went && !!r.s && r.walk.walk.length === 0 && r.walk.ptr[0] === 480 && r.walk.ptr[1] === 600 && r.s.kit.legend.length === n2, [r.went, r.s && r.s.kit.scope.msg, r.walk]);

    /* ------------------------------------------------------------ SCOPE, with nothing to do */
    console.log('\nSCOPE, WITH NOTHING TO DO');
    // That last one was a SCOPE with nothing to do: every thing has its name, and the legend comes out as it was.
    // It is to say so, and soon. And over a window with nothing in it to name, that it found nothing - and that
    // costs the legend there was nothing.
    check('asked for with nothing to do, SCOPE ends inside three seconds, saying by the pointer that nothing is new - and all it said on the way was that it was reading the screen, or had nothing to go round', r.ms < 3000 && r.s.kit.scope.msg === 'SCOPE: NOTHING NEW - ' + n2 + ' NAMED, AS BEFORE' && r.s.halo.say === r.s.kit.scope.msg && r.said.length >= 1 && r.said.every((t) => t === 'SCOPE: READING THE SCREEN' || t === 'SCOPE: NOTHING TO GO ROUND'), [r.said, r.ms, r.s.kit.scope.msg]);
    check('the page says the same on its SCOPE button', /SCOPE: NOTHING NEW - \d+ NAMED, AS BEFORE/.test(await says('#huScope', /NOTHING NEW/)), await says('#huScope', /./));
    // asked for in the corner the halo came up in: the pointer is put back there when SCOPE is done - by the program, which asks for no halo
    await move(640, 360); await sleep(2100);
    await move(0, 0); await up();
    await c.sim('/sim/walk?clear=1');
    await key(VK.K1);
    s = await c.until((x) => x.kit.scope.on, 2000, 15);
    s = await c.until((x) => !x.kit.scope.on, 8000);
    await sleep(900);
    const wk = await c.sim('/sim/walk');
    check('asked for in a corner, with something standing by it: SCOPE puts the pointer aside, and back in that corner when it is done - which is the program\'s doing, and brings up no halo', !!s && /NOTHING NEW/.test(s.kit.scope.msg) && wk.walk.length === 2 && wk.ptr[0] === 0 && wk.ptr[1] === 0 && (await c.state()).halo.up === false, [s && s.kit.scope.msg, wk]);
    await move(640, 360); await sleep(2100);
    // a window with nothing in it
    await c.sim('/sim/tips?win=380,520,200,160');
    await corners(); await up();
    await move(480, 600); await sleep(150);
    const tE = Date.now();
    await key(VK.K1);
    s = await c.until((x) => x.kit.scope.on, 2000, 15);
    s = await c.until((x) => !x.kit.scope.on, 8000);
    check('over a window with nothing in it to name it says that it found nothing, in red, and soon - and the legend is as it was: a legend is put away for another, not for none', !!s && Date.now() - tE < 3000 && s.kit.scope.msg === 'SCOPE FOUND NOTHING TO NAME HERE: THE LEGEND IS AS IT WAS' && s.halo.say === s.kit.scope.msg && s.kit.legend.length === n2 && toolsK.every((k) => near(leg(s, 'TOOL_' + String.fromCharCode(65 + +k.slice(2))), E[k])) && / 600x720 AT 0,0\n/.test(s.kit.text), s && [Date.now() - tE, s.kit.scope.msg, s.kit.legend.length, s.kit.text.split('\n')[0]]);
    await sleep(200);
    let eR = await c.sim('/sim/halo'), pR = null;
    if (eR.plate.up) pR = (await c.sim(`/sim/halo?at=${eR.plate.rect[0] + 3},${eR.plate.rect[1] + 3}`)).eye;
    check('red is the colour of the plate it says that on', !!pR && pR[0] === 0xB3 && pR[1] === 0x26 && pR[2] === 0x1E, [eR.plate, pR]);
    await c.sim('/sim/tips?win=0,0,600,720');

    /* ------------------------------------------------------------ CLEAR ALL */
    console.log('\nCLEAR ALL');
    // The slate, wiped: the legend, every routine, every list - and what the walk has learnt of names, so that the next
    // SCOPE goes round every thing afresh. Two taps, as for anything that cannot be taken back.
    await fetch(c.base + '/sim/names', { method: 'POST', body: JSON.stringify([]) });
    await c.sim('/sim/names?forget=1');
    r = await scopeFrom(300, 600);
    await clip('KEY ENTER\n');
    await corners(); await up(); await key(VK.K3); await c.until((x) => x.kit.lists.length > 0, 2000); await key(VK.ESC); await gone();
    s = await c.state();
    const full = [s.kit.legend.length, s.kit.routines.length, s.kit.lists.length];
    check('there is a legend, a routine and a list to clear - and the walk knows the names it has learnt', full[0] === before && full[1] >= 1 && full[2] >= 1 && r.went && r.s.kit.scope.msg === 'SCOPE DONE: ' + before + ' NAMED', [full, r.s.kit.scope.msg]);
    check('CLEAR ALL is on the page, by SCOPE and LOCK, and says what it clears', !(await pg.locator('#huKitClear').isDisabled()) && /^CLEAR ALL LEGEND · ROUTINES · LISTS$/.test(await says('#huKitClear', /CLEAR ALL/)), await says('#huKitClear', /./));
    await pg.locator('#huKitClear').click();
    await sleep(300);
    s = await c.state();
    check('tapped once it asks to be tapped again, saying what will go - and nothing has gone', new RegExp('^TAP AGAIN TO CLEAR ' + full[0] + ' NAMED · ' + full[1] + ' ROUTINES? · ' + full[2] + ' LISTS?$').test(await says('#huKitClear', /TAP AGAIN/)) && s.kit.legend.length === full[0] && s.kit.routines.length === full[1] && s.kit.lists.length === full[2], await says('#huKitClear', /./));
    await pg.locator('#huKitClear').click();
    s = await c.until((x) => x.kit.legend.length === 0, 2000);
    const keptK = JSON.parse(L.fs.readFileSync(L.path.join(L.WORK, 'huella-kit.json'), 'utf8'));
    const wiped = await says('#huKitClear', /^CLEAR ALL/);
    let boxK = '';
    for (const end = Date.now() + 3000; Date.now() < end; await sleep(40)) { boxK = await pg.locator('#huKitText').inputValue(); if (s && boxK === s.kit.text) break; }
    check('tapped twice, the slate is wiped: no legend, no routine, no list - on the page, in the box that is copied, and in the file they are kept in', !!s && s.kit.routines.length === 0 && s.kit.lists.length === 0 && /\nLEGEND\n# none yet: SCOPE makes it\n/.test(s.kit.text) && /\n# no routines yet: LOCK makes one\n/.test(s.kit.text) && !/ROUTINE "/.test(s.kit.text) && boxK === s.kit.text && (keptK.legend || []).length === 0 && (keptK.routines || []).length === 0 && (keptK.lists || []).length === 0 && s.kit.scope.msg === '', s && [s.kit.legend.length, s.kit.routines.length, s.kit.lists.length, s.kit.text, boxK === s.kit.text, s.kit.scope.msg, keptK]);
    await move(640, 360); await sleep(2100);
    await corners(); const upK = await up();
    const keysK = upK ? upK.halo.keys.map((k) => k.k + ' ' + k.label + ' ' + k.tone).join(' | ') : '';
    await key(VK.ESC); await gone();
    check('with nothing left to clear the button cannot be pressed - and the halo has nothing to send', /^CLEAR ALL LEGEND · ROUTINES · LISTS$/.test(wiped) && await pg.locator('#huKitClear').isDisabled() && /4 SEND (off|dim|none)/.test(keysK), [wiped, keysK]);
    r = await scopeFrom(300, 600);
    check('and the names the walk had learnt are gone with it: the next SCOPE goes round every thing afresh, and its legend is a new one', r.went && r.said.indexOf('SCOPE 10 OF 10, 6 NAMED') >= 0 && r.s.kit.scope.msg === 'SCOPE DONE: ' + before + ' NAMED' && names0.every((k) => !!leg(r.s, k)), [r.went, r.said, r.s.kit.scope.msg]);
    await fetch(c.base + '/sim/names', { method: 'POST', body: JSON.stringify([]) });
    await c.sim('/sim/names?forget=1');

    /* ------------------------------------------------------------ SCOPE, and what stops it */
    console.log('\nSCOPE, AND WHAT STOPS IT');
    const scoping = async () => {
      await move(640, 360); await sleep(300);
      await corners(); await up();
      await move(300, 600); await sleep(150);
      await key(VK.K1);
      return c.until((x) => x.kit.scope.on && x.kit.scope.walk === 'go', 12000);
    };
    s = await scoping();
    await c.api('/api/rec?on=1&delay=0', null);
    await c.api('/api/play?on=1&delay=0', null);
    await c.api('/api/overlay?on=0&names=0&hover=0', null);
    await sleep(400);
    let s2 = await c.state();
    check('while SCOPE is on nothing else is begun, and the overlay is left to it: a recording, a run and the overlay\'s switches are asked for, and none of them takes', !!s && s2.mode === 'idle' && s2.kit.scope.on && s2.overlay.on && s2.overlay.dark && s2.overlay.names && s2.overlay.hover, [s2.mode, s2.kit.scope.on, s2.overlay.on, s2.overlay.dark, s2.overlay.names, s2.overlay.hover]);
    check('the page says so: RECORD, PLAY and the overlay\'s switches cannot be pressed, and the strip says what stops it', await pg.locator('#huRec').isDisabled() && await pg.locator('#huPlay').isDisabled() && await pg.locator('#huOver').isDisabled() && /ESC OR ANY OF F1–F11 STOPS IT/.test(await says('#huStrip', /STOPS IT/)), await says('#huStrip', /./));
    check('the row of function keys is the program\'s own for as long as it lasts', s2.row.on === true, s2.row);
    await key(VK.F5);
    s = await c.until((x) => !x.kit.scope.on, 2000);
    await sleep(300);
    s2 = await c.state();
    check('a key of the row stops it: what had a name by then is the legend, the overlay is off again and the row is given back', !!s && /^SCOPE STOPPED: \d+ NAMED$/.test(s.kit.scope.msg) && s2.overlay.on === false && s2.row.on === false && s2.mode === 'idle' && near(leg(s2, 'SAVE'), E.save), [s && s.kit.scope.msg, s2.overlay.on, s2.row]);
    check('and RECORD on the page can be pressed again', !(await pg.locator('#huRec').isDisabled()), null);
    s = await scoping();
    await key(VK.ESC);
    s = await c.until((x) => !x.kit.scope.on, 2000);
    check('so does Esc', !!s && /^SCOPE STOPPED: \d+ NAMED$/.test(s.kit.scope.msg) && s.overlay.on === false, s && s.kit.scope.msg);
    s = await scoping();
    await corners(); await up();
    await key(VK.ESC);
    s = await gone();
    check('with the halo up Esc is the halo\'s: it puts the halo away, and SCOPE goes on', !!s && s.kit.scope.on, s && [s.halo.up, s.kit.scope.on]);
    await key(VK.ESC);
    s = await c.until((x) => !x.kit.scope.on, 2000);
    check('and pressed again, with the halo away, it stops SCOPE', !!s && /^SCOPE STOPPED/.test(s.kit.scope.msg), s && s.kit.scope.msg);

    /* ------------------------------------------------------------ SCOPE, where the halo cannot be kept out of pictures */
    console.log('\nSCOPE, WHERE THE HALO CANNOT BE KEPT OUT OF PICTURES');
    // On a Windows that cannot leave the halo out of pictures of the screen, a ring by the pointer would be read with
    // the rest - and taken for the label of whatever the pointer is on. So there nothing is by the pointer while SCOPE
    // reads; the page still says where it is, and the end is said by the pointer once the camera is off.
    await halo('?hides=0');
    await c.until((x) => x.halo.blind === true, 2000);
    await c.sim('/sim/names?forget=1');
    await move(640, 360); await sleep(2100);
    await corners(); await up();
    await move(300, 600); await sleep(150);
    const legWas = (await c.state()).kit.legend.map((e) => [e.name, e.x, e.y, e.kind].join()).sort().join(' ');
    await key(VK.K1);
    s = await c.until((x) => x.kit.scope.on, 2000, 15);
    let shown = 0, lk = 0;
    const strips = [];
    for (const end = Date.now() + 90000; s && Date.now() < end; await sleep(100)) {
      s = await c.state();
      if (!s.kit.scope.on) break;
      const hh = await halo();
      lk++; if (hh.ring.up || hh.plate.up || s.halo.aside) shown++;
      const t = (await pg.locator('#huStrip').innerText()).replace(/\s+/g, ' ').trim().replace(/ — THE POINTER GOES ROUND.*$/, '');
      if (t && t !== strips[strips.length - 1]) strips.push(t);
    }
    const nth = strips.map((t) => (/^SCOPE (\d+) OF 10/.exec(t) || [])[1]).filter(Boolean).map(Number);
    check('there nothing of the halo is by the pointer while SCOPE reads - and the page says where it is all the same, thing by thing', !!s && shown === 0 && lk > 20 && nth.length >= 6 && nth.every((n, i) => i === 0 || n >= nth[i - 1]) && nth[nth.length - 1] === 10 && /LOOKING AGAIN|LAST LOOK/.test(strips.join(' | ')), [shown, lk, strips]);
    await sleep(400);
    hA = await halo();
    const legNow = s ? s.kit.legend.map((e) => [e.name, e.x, e.y, e.kind].join()).sort().join(' ') : '';
    const endB = legNow === legWas ? 'SCOPE: NOTHING NEW - ' + before + ' NAMED, AS BEFORE' : 'SCOPE DONE: ' + before + ' NAMED';
    check('when it is done and the camera is off, how it ended is said by the pointer - "nothing new" where the legend came out as it was, and only there', !!s && s.kit.scope.msg === endB && hA.plate.up && (await c.state()).halo.hub === s.kit.scope.msg, [s && s.kit.scope.msg, endB, legNow === legWas, hA.plate]);
    await halo('?hides=1');
    await c.until((x) => x.halo.blind === false, 2000);

    /* ------------------------------------------------------------ SCOPE, with nobody to read the screen */
    console.log('\nSCOPE, WITH NOBODY TO READ THE SCREEN');
    // The reader is in the page. With the page shut SCOPE has nothing to go by: it is to say so within a few seconds,
    // by the pointer, and what may be the matter - not wait its twelve seconds out in silence.
    const legK = (await c.state()).kit.legend.length;
    await pg.goto('about:blank');
    await sleep(600);
    await move(640, 360); await sleep(2100);
    await corners(); await up();
    await move(300, 600); await sleep(150);
    const tN = Date.now();
    await key(VK.K1);
    s = await c.until((x) => x.kit.scope.on, 2000, 15);
    check('with the page shut SCOPE begins all the same, and says at once that it is reading the screen', !!s && s.kit.scope.says === 'SCOPE: READING THE SCREEN', s && s.kit.scope.says);
    s = await c.until((x) => /NO READING YET/.test(x.kit.scope.says), 6000);
    hA = await halo();
    const pN = hA.plate.up ? (await halo(`?at=${hA.plate.rect[0] + 3},${hA.plate.rect[1] + 3}`)).eye : null;
    check('inside three seconds it says by the pointer, in red, that there is no reading yet - and asks whether the page is open', !!s && Date.now() - tN < 3600 && s.kit.scope.says === 'SCOPE: NO READING YET - IS THE PAGE OPEN IN A BROWSER?' && s.halo.hub === s.kit.scope.says && !!pN && pN[0] === 0xB3 && pN[1] === 0x26 && pN[2] === 0x1E, [Date.now() - tN, s && s.kit.scope.says, pN]);
    s = await c.until((x) => !x.kit.scope.on, 14000);
    await sleep(300);
    hA = await halo();
    const pG = hA.plate.up ? (await halo(`?at=${hA.plate.rect[0] + 3},${hA.plate.rect[1] + 3}`)).eye : null;
    check('after twelve it gives up, and says so by the pointer, in red: the page read nothing - and the legend is as it was', !!s && Date.now() - tN > 11000 && s.kit.scope.msg === 'SCOPE GAVE UP: THE PAGE READ NOTHING. IS ITS TAB OPEN?' && s.kit.legend.length === legK && s.overlay.on === false && (await c.state()).halo.hub === s.kit.scope.msg && !!pG && pG[0] === 0xB3 && pG[1] === 0x26 && pG[2] === 0x1E, s && [Date.now() - tN, s.kit.scope.msg, s.kit.legend.length, pG]);
    await pg.goto(c.base + '/');
    await sleep(1200);

    /* ------------------------------------------------------------ SCOPE, held up */
    console.log('\nSCOPE, HELD UP');
    // The reader stops reading in the middle of a SCOPE - its tab is shut, or put to sleep. SCOPE has had its first
    // reading, so it is not the page that never read. It gets no further, and is to say so in red inside a few
    // seconds, and then to give up: with what it had read with the pointer aside for a legend, where it had read
    // anything so; with the legend as it was, where it had not; never calling itself done; and with the pointer put
    // back. Up to r28 it sat there for five minutes, or called it done after six seconds, and said nothing meanwhile.
    const legOf0 = (x) => x.kit.legend.map((e) => [e.name, e.x, e.y, e.kind].join()).sort().join(' ');
    // The page's readings are dropped on their way to the program, from the moment a test says so.
    let dropping = false;
    await pg.route('**/api/zones*', (route) => (dropping ? route.abort() : route.continue()));
    const drop = async (on) => {
      dropping = on;
      if (!on) { await sleep(3000); for (let i = pageErrors.length - 1; i >= 0; i--) if (/Failed to fetch/.test(pageErrors[i])) pageErrors.splice(i, 1); }   // what the page has to say of that is no error of its own
    };
    const heldUp = async (when) => {
      await move(640, 360); await sleep(2100);
      await corners(); await up();
      await move(50, 56); await sleep(300);
      await key(VK.K1);
      let x = await c.until((x) => x.kit.scope.on && when(x), 15000, 15);
      const began = !!x;
      await drop(true);
      const t = Date.now(), said = [];
      let red = 0, px = null;
      for (const end = Date.now() + 90000; Date.now() < end; await sleep(150)) {
        x = await c.state();
        if (!x.kit.scope.on) break;
        if (said[said.length - 1] !== x.kit.scope.says) said.push(x.kit.scope.says);
        if (!red && /^SCOPE WAITS: THE SCREEN IS STILL BEING READ$/.test(x.kit.scope.says)) {
          red = Date.now() - t;
          const hh = await halo();
          if (hh.plate.up) px = (await halo(`?at=${hh.plate.rect[0] + 3},${hh.plate.rect[1] + 3}`)).eye;
        }
      }
      const ms = Date.now() - t;
      await sleep(900);
      const ptr = (await c.sim('/sim/walk')).ptr;
      await drop(false);
      return { began, s: x, said, red, px, ms, ptr };
    };
    const isRed = (q) => !!q && q[0] === 0xB3 && q[1] === 0x26 && q[2] === 0x1E;
    await c.sim('/sim/names?forget=1');
    const legH = legOf0(await c.state());
    await c.sim('/sim/tips?win=0,0,90,110');                         // a small window: the word Desk, and two tools
    // The first reading reaches the program, and no more - on a screen where a caret blinks, so that the first is
    // soon not the newest picture there is: nothing is ever read of the screen as it stands with the pointer aside.
    await c.sim('/sim/blink?at=900,300&ms=130');
    let hu = await heldUp((x) => x.overlay.boxes > 0);
    await c.sim('/sim/blink');
    check('the reader gone after SCOPE\'s first reading: inside a few seconds SCOPE says by the pointer, in red, that it waits for the screen to be read', hu.began && hu.red > 0 && hu.red < 9000 && isRed(hu.px) && hu.said.every((t) => !/ OF /.test(t)), [hu.began, hu.red, hu.px, hu.said]);
    check('after three quarters of a minute of that it gives up, and says what it was waiting for - not after five minutes, and not called done', !hu.s.kit.scope.on && hu.ms > 44000 && hu.ms < 70000 && hu.s.kit.scope.msg === 'SCOPE GAVE UP: THE SCREEN IS STILL BEING READ' && hu.s.halo.say === hu.s.kit.scope.msg, [hu.ms, hu.s.kit.scope.msg]);
    check('the legend is as it was, and the pointer is put back where it was found', legOf0(hu.s) === legH && hu.s.kit.legend.length === before && hu.ptr[0] === 50 && hu.ptr[1] === 56, [hu.s.kit.legend.length, hu.ptr]);
    // the reader gone in the middle of a round: there is a reading taken with the pointer aside, from when the round was drawn up
    hu = await heldUp((x) => /^SCOPE 1 OF 2/.test(x.kit.scope.says));
    check('the reader gone in the middle of a round: SCOPE goes on to the end of the round with nothing read, and then says in red that it waits for the screen to be read', hu.began && hu.red > 0 && hu.red < 25000 && isRed(hu.px) && hu.said.some((t) => /^SCOPE 2 OF 2/.test(t)), [hu.began, hu.red, hu.px, hu.said]);
    check('it knows of nothing left to go round, so it does not wait long for a last reading that will not come: it gives up, and says it was cut short - not that it is done', !hu.s.kit.scope.on && hu.ms < 30000 && hu.s.kit.scope.msg === 'SCOPE CUT SHORT, IT WAS HELD UP: 1 NAMED' && hu.s.halo.say === hu.s.kit.scope.msg, [hu.ms, hu.s.kit.scope.msg]);
    check('with a legend made of what it had read with the pointer aside - the word that is printed there, and no tool it never saw the label of - and the pointer put back', hu.s.kit.legend.length === 1 && hu.s.kit.legend[0].name === 'DESK' && / 90x110 AT 0,0\n/.test(hu.s.kit.text) && hu.ptr[0] === 50 && hu.ptr[1] === 56, [hu.s.kit.legend.map((e) => e.name), hu.ptr]);
    s = await c.until((x) => x.overlay.on === false && x.mode === 'idle', 5000);
    await c.sim('/sim/tips?win=0,0,600,720');
    // and the legend of the whole window again, for what follows
    r = await scopeFrom(300, 600);
    check('with the page back, SCOPE over the whole window is as it was before any of that', r.went && !!r.s && r.s.kit.scope.msg === 'SCOPE DONE: ' + before + ' NAMED' && names0.every((k) => !!leg(r.s, k)), [r.went, r.s && r.s.kit.scope.msg]);

    /* ------------------------------------------------------------ SCOPE, on a screen that never stands still */
    console.log('\nSCOPE, ON A SCREEN THAT NEVER STANDS STILL');
    // A caret blinks in another window, faster than the reader reads: there is always a newer picture of the screen
    // than the one that has been read. A walk that holds out for the newest picture never begins there - r28 gave up
    // after six seconds, the pointer still on the tool it was found on, and made its legend of the screen as it
    // stood then. SCOPE is to go by a reading of the screen as it has stood since the hands came off it, whatever
    // has blinked since: it goes round every thing, and its legend is whole.
    const legOf = legOf0;
    const cdp = await ctx.newCDPSession(pg);
    await c.sim('/sim/names?forget=1');
    const legS = legOf(await c.state());
    await cdp.send('Emulation.setCPUThrottlingRate', { rate: 6 });   // the reader, six times slower
    await c.sim('/sim/blink?at=900,300&ms=130');
    r = await scopeFrom(300, 600);
    await c.sim('/sim/blink');
    await cdp.send('Emulation.setCPUThrottlingRate', { rate: 1 });
    const endS = legOf(r.s) === legS ? 'SCOPE: NOTHING NEW - ' + before + ' NAMED, AS BEFORE' : 'SCOPE DONE: ' + before + ' NAMED';
    console.log('        (' + (r.ms / 1000).toFixed(1) + ' s: ' + r.said.join(' / ') + ')');
    check('with a caret blinking on the screen faster than the reader reads, SCOPE goes round all the same: every thing, each by its number', r.went && r.said.indexOf('SCOPE 1 OF 10') >= 0 && r.said.some((t) => /^SCOPE 10 OF 10, 6 NAMED$/.test(t)) && r.said.every((t) => !/NOTHING TO GO ROUND|GAVE UP/.test(t)), [r.went, r.said]);
    check('and its legend is whole: every tool by the name its label gave it, and how it ended is said as ever', !!r.s && r.s.kit.scope.msg === endS && r.s.kit.legend.length === before && names0.every((k) => !!leg(r.s, k)) && r.log.length === 0, [r.s && r.s.kit.scope.msg, endS, r.s && r.s.kit.legend.length]);

    /* ------------------------------------------------------------ a Windows that says it leaves the halo out of pictures, and does not */
    console.log('\nA WINDOWS THAT SAYS IT LEAVES THE HALO OUT OF PICTURES, AND DOES NOT');
    // Since r29 a plate goes with the pointer while SCOPE reads - which only does no harm where the camera is kept
    // from it. Windows is asked to see to that, and says whether it can. This one says it can, and leaves the plate in
    // every picture all the same. The program is to find its own plate in its own picture, and be from then on the
    // plainer thing it is where Windows cannot: nothing by the pointer while SCOPE reads, and a legend with nothing of
    // the plate in it. (This comes last: there is no going back from it while the program runs.)
    await c.sim('/sim/names?forget=1');
    await move(640, 360); await sleep(2100);
    await move(300, 600); await sleep(700);
    s = await c.state();
    check('to begin with it is a Windows that leaves the halo out, as far as the program knows', s.halo.blind === false && s.halo.leak === false && s.halo.up === false, s.halo);
    await halo('?lies=1');
    const legL = legOf(s), tL = Date.now();
    await c.api('/api/scope?on=1', null);                             // from the page: no halo has been up, and the first of it a camera can have is SCOPE's plate
    s = await c.until((x) => x.kit.scope.on, 2000, 15);
    const sL = await c.until((x) => x.halo.leak === true, 6000, 20);
    const msL = Date.now() - tL;
    let upL = 0, lkL = 0;
    for (const end = Date.now() + 90000; s && Date.now() < end; await sleep(100)) {
      s = await c.state();
      if (!s.kit.scope.on) break;
      const hh = await halo();
      lkL++; if (hh.ring.up || hh.plate.up || s.halo.aside) upL++;
    }
    check('it finds its own plate in its camera\'s picture inside two seconds - and from then on nothing is by the pointer while SCOPE reads', !!sL && msL < 2500 && sL.halo.blind === true && sL.halo.seen === true && upL === 0 && lkL > 20, [msL, sL && [sL.halo.blind, sL.halo.leak], upL, lkL]);
    const endL = s && legOf(s) === legL ? 'SCOPE: NOTHING NEW - ' + before + ' NAMED, AS BEFORE' : 'SCOPE DONE: ' + before + ' NAMED';
    check('SCOPE goes on to its end, and its legend is whole, with nothing of the plate in it: no thing is called by what SCOPE said of itself', !!s && s.kit.scope.msg === endL && s.kit.legend.length === before && names0.every((k) => !!leg(s, k)) && s.kit.legend.every((e) => !/SCOPE|READING|LOOKING|NAMED|_OF_/.test(e.name)), s && [s.kit.scope.msg, s.kit.legend.map((e) => e.name).join(' ')]);
    check('and the page says what was found', /YES · THIS WINDOWS DID NOT LEAVE IT OUT/.test(await says('#huHaloShow', /DID NOT/)) && /found it in its own/.test(await says('#huHaloNote', /found it/)) && await pg.locator('#huHaloShow').isDisabled(), [await says('#huHaloShow', /./), await says('#huHaloNote', /./)]);

    check('the page raised no error of its own', pageErrors.length === 0, pageErrors);
  } finally {
    if (ctx) await ctx.close();
    await br.close();
    sim.proc.kill();
    L.fs.writeFileSync(L.path.join(L.WORK, 'kit-sim.log'), sim.log());
  }
  const t = L.tally();
  console.log(`\n${t.pass} passed, ${t.fail} failed` + (t.fail ? ':\n  ' + t.fails.join('\n  ') : ''));
  process.exit(t.fail ? 1 : 0);

})().catch((e) => { console.error(e); process.exit(2); });
