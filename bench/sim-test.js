// HUELLA r30 on the stand-in screen: the real page in a real browser, the stand-in for the mouse, the keys and the hands.
// Run through run.sh, which builds the stand-in first:  ./run.sh <the source> sim
// What r10 brought - the wheel turning, the wheel pressed down, notes on every step, no note box - and a pass over
// what r9 already did. On this screen nothing scrolls: how far a page goes for a turn is scroll-test.js's business.
const L = require('./lib.js'), S = require('./screens.js');
const { sleep, check } = L;
const enc = encodeURIComponent;
const VK = { L: 1, R: 2, M: 4, ESC: 27, CTRL: 162, SHIFT: 160, F5: 116, F6: 117, A: 65, B: 66, C: 67, H: 72, I: 73, X: 88 };

(async () => {
  const br = await L.browser();
  const at = {};
  for (const k of Object.keys(S)) at[k] = await L.screenshot(br, S[k], L.path.join(L.WORK, 'screens', k + '.png'));
  const png = (k) => L.path.join(L.WORK, 'screens', k + '.png');
  const A = at.a, B = at.b;

  // a macro as r9 wrote them, on disk before the program starts: a click, a double right click under Ctrl, a selection
  // with its note, a typed step, and a left click r9 would no longer have counted double
  const macroFile = L.path.join(L.WORK, 'huella-macro.json');
  L.fs.copyFileSync(L.path.join(__dirname, 'fixtures', 'r9-macro.json'), macroFile);

  const port = 9392, sim = L.startSim(L.path.join(L.WORK, 'huella-sim'), port, png('a'), L.WORK);
  const c = L.client(port);
  const pageErrors = [];
  let ctx;
  try {
    await c.up();
    ctx = await br.newContext({ viewport: { width: 1300, height: 900 } });
    const pg = await ctx.newPage();
    pg.on('pageerror', (e) => pageErrors.push(e.message));
    // A request the program turns down - a run that was stopped while the page was in the middle of a step - is said on the
    // console by the browser itself; so is the icon no page of this program has. Neither is an error of the page's own.
    pg.on('console', (m) => { if (m.type() === 'error' && !/Failed to load resource/.test(m.text())) pageErrors.push('console: ' + m.text()); });
    await pg.goto(c.base + '/');
    await sleep(800);

    const down = (x, y, vk = VK.L, ms = 60) => c.sim(`/sim/down?x=${x}&y=${y}&vk=${vk}&ms=${ms}`);
    // A key of the row is heard twice, as on the real thing: Windows hands it over, and the ears hear it a few thousandths
    // of a second later. A test that starts something new inside that moment would have it ended by the same press: no
    // hand is that quick, so the test waits for the press to be over.
    const key = async (vk, ms = 60) => { const r = await c.sim(`/sim/down?vk=${vk}&ms=${ms}`); if (vk >= 112 && vk <= 122 || vk === 27) await sleep(ms + 80); return r; };
    const wheel = (x, y, o) => c.sim(`/sim/wheel?x=${x}&y=${y}&dy=${o.dy || 0}&dx=${o.dx || 0}&n=${o.n || 1}&ms=${o.ms || 0}`);
    const title = (t) => c.sim('/sim/title?t=' + enc(t));
    const screen = (k) => c.sim('/sim/screen?png=' + enc(png(k)));
    const rec = async (delay = 0) => { await c.api('/api/rec?on=1&delay=' + delay, null); return c.until((s) => s.mode === 'rec' && s.arm === 0 && (s.wheel.on || s.wheel.err), 9000); };
    const endRec = async () => { await key(VK.F5); return c.until((s) => s.mode === 'idle'); };
    const allRead = (n) => c.until((s) => s.steps.length === n && s.steps.every((x) => x.keys || (x.read && (!x.to || x.to.read))), 20000);
    const play = (delay = 0) => c.api('/api/play?on=1&delay=' + delay, null);
    const ended = (ms = 30000) => c.until((s) => s.mode === 'idle' && s.last && (s.last.state === 'done' || s.last.state === 'stopped'), ms);
    const hands = async (clear) => c.sim('/sim/log' + (clear ? '?clear=1' : ''));
    const near = (a, b, d = 3) => Math.abs(a - b) <= d;

    /* ------------------------------------------------------------ an r9 macro is still read */
    console.log('\nAN R9 MACRO ON DISK');
    let s = await c.state();
    check('the program says it is r30', s.rev === 'r30');
    check('a macro written by r9 is loaded: 5 steps', s.steps.length === 5, s.steps.length);
    check('its selection kept its ends, its print and its note', !!s.steps[2].to && s.steps[2].to.x === 900 && /field engineer/.test(s.steps[2].sel) && s.steps[2].note === 'box');
    check('its typed step kept its keys', s.steps[3].keys.length === 2 && s.steps[3].typed === 'ab');
    check('its double right click under Ctrl is still one', s.steps[1].button === 'right' && s.steps[1].count === 2 && JSON.stringify(s.steps[1].mods) === '["ctrl"]');
    check('a left click an older rev counted double is one click', s.steps[4].count === 1);
    check('nothing is said about a note box any more', s.box === undefined && s.wheel && s.wheel.on === false);
    check('the page shows 5 steps, each with a note field', await pg.locator('.hu-step').count() === 5 && await pg.locator('input.hu-note').count() === 5);
    check('a note written with r9 stands in its field', await pg.locator('input.hu-note').nth(2).inputValue() === 'box');
    await c.api('/api/clear', null);
    s = await c.until((s) => s.steps.length === 0);
    check('CLEAR empties the macro', !!s);

    /* ------------------------------------------------------------ recording: the wheel, the wheel pressed down */
    console.log('\nRECORDING');
    await title('Jobs - Test Browser');
    s = await rec(0);
    check('a recording is on and the wheel is being listened to', !!s && s.wheel.on === true && s.wheel.err === '');
    await sleep(500);
    const P2 = { x: A.p2.x, y: A.p2.y };
    await down(A.showall.x, A.showall.y); await sleep(300);                       // 1  a left click
    await wheel(P2.x, P2.y, { dy: -120, n: 3, ms: 150 }); await sleep(700);        // 2  three notches down, over print
    await wheel(P2.x, P2.y, { dy: -120, n: 2, ms: 80 });                           // 3  after a pause: a new turn
    await wheel(P2.x, P2.y, { dy: 120, n: 1 }); await sleep(600);                  // 4  the other way at once: a new turn
    await wheel(900, 400, { dy: -120 }); await wheel(300, 400, { dy: -120 }); await sleep(600);   // 5, 6  the cursor has moved off
    await key(VK.CTRL, 800); await sleep(120);
    await wheel(900, 400, { dy: 120, n: 2, ms: 60 }); await sleep(900);            // 7  under Ctrl
    await wheel(900, 400, { dx: 120, n: 2, ms: 60 }); await sleep(600);            // 8  sideways
    await down(A.job1.x, A.job1.y, VK.M); await sleep(300);                        // 9  the wheel pressed down on a link
    await down(A.job2.x, A.job2.y, VK.M, 300); await sleep(100);
    await c.sim(`/sim/move?x=${A.job2.x + 90}&y=${A.job2.y}`); await sleep(400);   // 10 the wheel pressed down, and the cursor travels
    check('while a recording is on the page asks for no note', await pg.locator('input.hu-note').count() === 0);
    await down(A.p1.x0 + 6, A.p1.y0 + 10, VK.L, 400); await sleep(120);
    await c.sim(`/sim/move?x=${A.p2.x}&y=${A.p2.y}`); await sleep(500);            // 11 a selection
    check('a selection brings no note box up', (await fetch(c.base + '/sim/note')).status === 404);
    await key(VK.A); await sleep(90); await key(VK.B); await sleep(200);
    await wheel(900, 400, { dy: -120 }); await sleep(600);                         // 12 typed, 13 the wheel
    await key(VK.C); await sleep(250);                                             // 14 typed
    await title('HUELLA r10 · the page');
    await wheel(900, 400, { dy: -120, n: 2, ms: 40 }); await down(500, 500, VK.M); await down(500, 500, VK.L); await sleep(300);
    await title('Jobs - Test Browser');
    s = await allRead(14);
    check('fourteen steps, all read', !!s, s ? 0 : (await c.state()).steps.map((x) => x.wheel ? 'wheel' : x.keys ? 'keys' : x.button));
    s = await endRec();
    const st = s.steps;
    const kind = (x) => x.wheel ? 'wheel' : x.keys ? 'keys' : x.to ? 'select' : x.button;
    check('in the order they were made', JSON.stringify(st.map(kind)) === JSON.stringify(['left', 'wheel', 'wheel', 'wheel', 'wheel', 'wheel', 'wheel', 'wheel', 'middle', 'middle', 'select', 'keys', 'wheel', 'keys']), st.map(kind));
    check('1: a left click, found by its print', st[0].button === 'left' && st[0].what.text === 'Show all');
    check('2: three moves of the wheel are one turn: 3 notches down', st[1].wheel.dy === -360 && st[1].wheel.n === 3 && !st[1].wheel.dx, st[1].wheel);
    check('2: it took as long as the moves took', st[1].wheel.ms >= 60 && st[1].wheel.ms <= 400, st[1].wheel.ms);
    check('2: where the cursor stood, on a screen of that size', st[1].x === P2.x && st[1].y === P2.y && st[1].screen[0] === 1280 && st[1].screen[1] === 720);
    check('2: and what stood under it', !!st[1].what && /^(on|near)$/.test(st[1].what.kind) && !!st[1].what.text, st[1].what);
    check('2: in the window it was turned over', st[1].win === 'Jobs - Test Browser');
    check('3: after a pause, a new turn - and the pause is its gap', st[2].wheel.dy === -240 && st[2].wheel.n === 2 && st[2].gap >= 600, [st[2].wheel, st[2].gap]);
    check('4: the other way is a new turn at once', st[3].wheel.dy === 120 && st[3].wheel.n === 1 && st[3].gap < 400, [st[3].wheel, st[3].gap]);
    check('5, 6: a cursor that has moved off begins a new turn', st[4].x === 900 && st[5].x === 300 && st[4].wheel.dy === -120 && st[5].wheel.dy === -120);
    check('7: Ctrl held while the wheel turned stays with the turn', JSON.stringify(st[6].mods) === '["ctrl"]' && st[6].wheel.dy === 240, [st[6].mods, st[6].wheel]);
    check('7: and leaves no typed step of its own', !st.some((x) => x.keys && /CTRL/.test(x.typed)));
    check('8: a wheel turned sideways', st[7].wheel.dx === 240 && st[7].wheel.dy === 0 && st[7].wheel.n === 2, st[7].wheel);
    check('9: the wheel pressed down is a click, found by its print', st[8].button === 'middle' && st[8].count === 1 && st[8].what.text === 'Operations Engineer' && st[8].what.type === 'link', st[8].what);
    check('10: and is a click wherever it comes up', st[9].button === 'middle' && !st[9].to && st[9].what.text === 'Controls Engineer');
    check('11: a left press that travels is still a selection, with the print between', !!st[10].to && st[10].sel.length > 40 && /field engineer/.test(st[10].sel), st[10].sel);
    check('11: and no note was asked for', st[10].note === undefined);
    check('12, 13, 14: a turn of the wheel ends what was being typed', st[11].typed === 'ab' && !!st[12].wheel && st[13].typed === 'c', [st[11].typed, st[13].typed]);
    check('nothing done over the program’s own page is kept', st.length === 14);
    check('the wheel is no longer listened to once the recording is over', !!(await c.until((s) => s.mode === 'idle' && s.wheel.on === false, 1000)));

    const m = await c.macro();
    const text = (await c.api('/api/macro')).body;
    check('the macro says it is r30 and explains a turn of the wheel', m.rev === 'r30' && /turn of the wheel/.test(m.note) && /middle/.test(m.note));
    const wk = Object.keys(m.steps[1]).sort().join(',');
    check('a turn on disk carries only what it means', wk === 'gap,id,read,screen,what,wheel,win,x,y' || wk === 'alt,gap,id,read,screen,what,wheel,win,x,y', wk);
    check('the file on disk is the same macro', JSON.stringify(JSON.parse(L.fs.readFileSync(macroFile, 'utf8')).steps.map((x) => x.id)) === JSON.stringify(m.steps.map((x) => x.id)));
    const rows = await pg.locator('.hu-step').allInnerTexts();
    check('the page: a turn reads as a turn', /WHEEL\s*DOWN 3 NOTCHES\s+·\s+THE PAGE DID NOT MOVE\s+over/.test(rows[1]) && /3 MOVES IN \d+ MS/.test(rows[1]), rows[1]);
    check('the page: Ctrl and the wheel', /CTRL \+ WHEEL/.test(rows[6]) && /UP 2 NOTCHES/.test(rows[6]), rows[6]);
    check('the page: sideways', /RIGHT 2 NOTCHES/.test(rows[7]), rows[7]);
    check('the page: the wheel pressed down', /MIDDLE CLICK/.test(rows[8]), rows[8]);

    /* ------------------------------------------------------------ while nothing is on */
    console.log('\nWHILE NOTHING IS ON');
    let w = await wheel(900, 400, { dy: -120, n: 3, ms: 60 });
    check('the wheel is not listened to', w.on === false);
    const tok0 = (await c.state()).play.tok;
    await down(A.job1.x, A.job1.y, VK.M); await sleep(700);
    s = await c.state();
    check('a click of the wheel starts no run', s.mode === 'idle' && s.play.tok === tok0);
    check('and neither is kept', s.steps.length === 14);
    await c.api('/api/rec?on=1&delay=1500', null);
    await sleep(350);
    await wheel(900, 400, { dy: -120 }); await down(A.job1.x, A.job1.y, VK.M); await sleep(200);
    s = await c.state();
    check('during the wait before a recording nothing is kept', s.mode === 'rec' && s.arm > 0 && s.steps.length === 14, [s.arm, s.steps.length]);
    await c.until((s) => s.arm === 0, 4000); await sleep(300);
    await wheel(900, 400, { dy: -120 }); await sleep(300);
    s = await endRec();
    check('and after it, everything is', s.steps.length === 15 && !!s.steps[14].wheel, s.steps.length);

    /* ------------------------------------------------------------ notes, once the recording is done */
    console.log('\nNOTES');
    await sleep(400);
    check('every step has a note field', await pg.locator('input.hu-note').count() === 15);
    const note = async (i, t) => { const f = pg.locator('input.hu-note').nth(i); await f.fill(t); await f.press('Enter'); await sleep(350); };
    await note(1, 'reading the job description');
    await note(11, 'typed for the test');
    await note(8, 'open it in a new tab');
    let mm = await c.macro();
    check('a note on a turn of the wheel is kept', mm.steps[1].note === 'reading the job description');
    check('a note on a typed step is kept', mm.steps[11].note === 'typed for the test');
    check('a note on a click is kept', mm.steps[8].note === 'open it in a new tab');
    check('and is on disk', JSON.parse(L.fs.readFileSync(macroFile, 'utf8')).steps[8].note === 'open it in a new tab');
    await note(11, '');
    mm = await c.macro();
    check('a note emptied is a note taken away', mm.steps[11].note === undefined);
    check('the field shows what was written', await pg.locator('input.hu-note').nth(1).inputValue() === 'reading the job description');
    await rec(0); await sleep(300);
    check('while recording the note is shown, not asked for', await pg.locator('input.hu-note').count() === 0 && /NOTE · reading the job description/.test(await pg.locator('.hu-step').nth(1).innerText()));
    await endRec();

    /* ------------------------------------------------------------ a run: the hands turn the wheel and press it */
    console.log('\nA RUN');
    await c.api('/api/clear', null); await c.until((s) => s.steps.length === 0);
    await rec(0); await sleep(400);
    await down(A.showall.x, A.showall.y); await sleep(300);
    await wheel(P2.x, P2.y, { dy: -120, n: 3, ms: 150 }); await sleep(600);
    await down(A.job1.x, A.job1.y, VK.M); await sleep(300);
    await key(VK.CTRL, 700); await sleep(120); await wheel(900, 400, { dy: 120, n: 2, ms: 60 }); await sleep(800);
    await key(VK.H); await sleep(90); await key(VK.I); await sleep(250);
    await allRead(5);
    s = await endRec();
    check('a macro of five steps to run', s.steps.length === 5, s.steps.length);
    await hands(true);
    await play(0);
    await sleep(600);
    s = await ended();
    check('it runs to its end', !!s && s.last.ok === true && s.last.msg === 'RAN ALL 5 STEPS', s && s.last);
    let log = await hands();
    const iClick = log.findIndex((e) => e.button === 'left' && e.count === 1);
    const wDown = log.map((e, i) => [e, i]).filter(([e]) => e.wheel && e.dy < 0);
    const iMid = log.findIndex((e) => e.button === 'middle');
    const iCtrl = log.findIndex((e) => e.vk === VK.CTRL && e.down), iCtrlUp = log.findIndex((e) => e.vk === VK.CTRL && !e.down);
    const wUp = log.map((e, i) => [e, i]).filter(([e]) => e.wheel && e.dy > 0);
    const iH = log.findIndex((e) => e.vk === VK.H && e.down);
    check('the left click lands on its thing', iClick >= 0 && near(log[iClick].x, A.showall.x) && near(log[iClick].y, A.showall.y), log[iClick]);
    check('the wheel is turned three notches down, a notch at a time', wDown.length === 3 && wDown.every(([e]) => e.dy === -120 && e.dx === 0), wDown.map(([e]) => e.dy));
    check('over the point it was turned at', wDown.every(([e]) => e.x === P2.x && e.y === P2.y));
    check('the wheel is pressed down on its link', iMid >= 0 && log[iMid].count === 1 && near(log[iMid].x, A.job1.x) && near(log[iMid].y, A.job1.y), log[iMid]);
    check('Ctrl goes down round the turn that was made under it', wUp.length === 2 && iCtrl >= 0 && iCtrl < wUp[0][1] && wUp[1][1] < iCtrlUp, [iCtrl, wUp.map(([, i]) => i), iCtrlUp]);
    check('and it all comes in the order it was recorded', iClick < wDown[0][1] && wDown[2][1] < iMid && iMid < iCtrl && iCtrlUp < iH, [iClick, wDown.map(([, i]) => i), iMid, iCtrl, iCtrlUp, iH]);
    check('what was typed is typed', log.filter((e) => e.down && (e.vk === VK.H || e.vk === VK.I)).length === 2);
    const rr = await pg.locator('.hu-step').allInnerTexts();
    check('the page says what each step did', /CLICKED ON/.test(rr[0]) && /WHEEL · PAGE DID NOT MOVE, AS RECORDED/.test(rr[1].split('\n').pop()) && /MIDDLE CLICKED ON/.test(rr[2]) && /TYPED/.test(rr[4]), rr.map((r) => r.split('\n').pop()));

    await screen('b'); await hands(true);
    await play(0); await sleep(600);
    s = await ended();
    log = await hands();
    const c2 = log.find((e) => e.button === 'left'), m2 = log.find((e) => e.button === 'middle'), w2 = log.filter((e) => e.wheel && e.dy < 0);
    check('the page has moved: the clicks follow their things', !!s && s.last.ok && near(c2.y, B.showall.y) && near(m2.y, B.job1.y) && B.job1.y - A.job1.y === 100, [c2, m2]);
    check('and the wheel is turned where it was turned', w2.length === 3 && w2.every((e) => e.x === P2.x && e.y === P2.y));

    await screen('d'); await hands(true);
    await play(0);
    s = await c.until((s) => s.mode === 'play' && s.play.at.gate === 'NOT FOUND', 20000);
    check('a middle click that is not on the screen holds the run', !!s && s.play.at.i === 2, s && s.play.at);
    let bar = await c.sim('/sim/bar');
    check('the bar asks for a middle click', /YOUR NEXT MIDDLE CLICK COUNTS AS THIS STEP/.test(bar.hint), bar.hint);
    check('the wheel had been turned before the run was held', (await hands()).filter((e) => e.wheel).length === 3);
    await down(900, 600, VK.L); await sleep(500);
    check('a left click does not answer for it', (await c.state()).play.at.gate === 'NOT FOUND');
    await wheel(900, 600, { dy: -120, n: 2 }); await sleep(300);
    check('nor does the user’s own wheel, which nobody listens to', (await c.state()).play.at.gate === 'NOT FOUND' && (await c.state()).wheel.on === false);
    await down(A.job1.x, A.job1.y, VK.M);
    s = await ended();
    check('the user’s own middle click does, and the run goes on to its end', !!s && s.last.ok === true && JSON.stringify(s.last.byHand) === '[2]' && /1 BY HAND/.test(s.last.msg), s && s.last);
    await screen('a');

    await c.api('/api/clear', null); await c.until((s) => s.steps.length === 0);
    await screen('c'); await rec(0); await sleep(400);
    await wheel(640, 500, { dy: -120, n: 2, ms: 60 }); await sleep(600); await wheel(640, 500, { dy: 120, n: 1 }); await sleep(300);
    await allRead(2); await endRec();
    await hands(true); await play(0); s = await ended();
    log = await hands();
    check('a turn over nothing recognised is turned all the same, and never holds a run', !!s && s.last.ok === true && log.filter((e) => e.wheel).map((e) => e.dy).join() === '-120,-120,120', [s && s.last, log]);

    await c.api('/api/clear', null); await c.until((s) => s.steps.length === 0);
    await rec(0); await sleep(400);
    await wheel(640, 500, { dy: -120, n: 40, ms: 3200 }); await sleep(300);
    s = await endRec();
    check('forty moves in three seconds are one turn', s.steps.length === 1 && s.steps[0].wheel.n === 40 && s.steps[0].wheel.dy === -4800, s.steps.map((x) => x.wheel));
    await hands(true); await play(0);
    await c.until((s) => s.mode === 'play' && s.play.at.text.startsWith('WHEEL'), 8000);
    await sleep(900);
    bar = await c.sim('/sim/bar');
    check('the bar says the wheel is being turned', /^WHEEL DOWN 40 NOTCHES AT 640, 500$/.test(bar.line), bar.line);
    await key(VK.F6);
    s = await ended();
    log = await hands();
    const turned = log.filter((e) => e.wheel).length;
    check('a function key stops the run in the middle of a turn', !!s && s.last.ok === false && /stopped with F6/.test(s.last.msg) && turned > 2 && turned < 40, [s && s.last, turned]);
    await hands(true); await play(0); s = await ended();
    log = await hands();
    check('left alone, the whole turn is made: forty moves, 4800 in all', !!s && s.last.ok === true && log.filter((e) => e.wheel).length === 40 && log.filter((e) => e.wheel).reduce((a, e) => a + e.dy, 0) === -4800);

    await c.api('/api/clear', null); await c.until((s) => s.steps.length === 0);
    await rec(0); await sleep(400);
    await wheel(640, 500, { dy: -30, n: 8, ms: 160 }); await sleep(600);          // a finer wheel: a quarter of a notch at a time
    await wheel(640, 500, { dy: -6, n: 200, ms: 1000 }); await sleep(600);        // a touchpad: a great many small moves
    await key(VK.SHIFT, 700); await sleep(120); await wheel(640, 500, { dy: -120, n: 2, ms: 60 }); await sleep(800);
    s = await endRec();
    check('a fine wheel: eight quarter-notches are two notches', s.steps.length === 3 && s.steps[0].wheel.dy === -240 && s.steps[0].wheel.n === 8, s.steps.map((x) => x.wheel));
    check('two hundred small moves are one turn of ten notches', s.steps[1].wheel.dy === -1200 && s.steps[1].wheel.n === 200, s.steps[1] && s.steps[1].wheel);
    check('Shift held while the wheel turned stays with the turn', JSON.stringify(s.steps[2].mods) === '["shift"]' && !s.steps.some((x) => x.keys), [s.steps[2].mods, s.steps.length]);
    check('the page counts them in notches', /DOWN 2 NOTCHES/.test((await pg.locator('.hu-step').allInnerTexts())[0]) && /DOWN 10 NOTCHES/.test((await pg.locator('.hu-step').allInnerTexts())[1]));
    await hands(true); await play(0); s = await ended();
    log = await hands();
    const w8 = log.filter((e) => e.wheel);
    const iShift = log.findIndex((e) => e.vk === VK.SHIFT && e.down), iShiftUp = log.findIndex((e) => e.vk === VK.SHIFT && !e.down);
    check('the run turns the fine wheel as finely: eight moves of 30', !!s && s.last.ok && w8.slice(0, 8).every((e) => e.dy === -30), w8.slice(0, 8).map((e) => e.dy));
    check('a great many moves are made in sixty, the same distance in all', w8.length === 8 + 60 + 2 && w8.slice(8, 68).reduce((a, e) => a + e.dy, 0) === -1200, [w8.length, w8.slice(8, 68).reduce((a, e) => a + e.dy, 0)]);
    check('Shift goes down round the turn made under it', iShift >= 0 && iShift < log.indexOf(w8[68]) && log.indexOf(w8[69]) < iShiftUp);

    /* ------------------------------------------------------------ what r9 did, still done */
    console.log('\nWHAT R9 DID');
    await screen('a');
    await c.api('/api/clear', null); await c.until((s) => s.steps.length === 0);
    await rec(0); await sleep(400);
    await down(A.job0.x, A.job0.y, VK.R, 50); await sleep(150); await down(A.job0.x, A.job0.y, VK.R, 50); await sleep(400);   // a double click of the right button
    await down(A.showall.x, A.showall.y, VK.L, 50); await sleep(150); await down(A.showall.x, A.showall.y, VK.L, 50); await sleep(400);   // two left clicks
    await down(A.job1.x, A.job1.y, VK.M, 50); await sleep(150); await down(A.job1.x, A.job1.y, VK.M, 50); await sleep(400);   // two clicks of the wheel
    await down(A.p1.x0 + 6, A.p1.y0 + 10, VK.L, 400); await sleep(120); await c.sim(`/sim/move?x=${A.p2.x}&y=${A.p2.y}`); await sleep(500);
    await key(VK.X); await sleep(250);
    await allRead(7);
    s = await endRec();
    check('two quick right clicks are one double click; two left, or two of the wheel, are two clicks', s.steps.length === 7 && s.steps[0].count === 2 && s.steps[1].count === 1 && s.steps[2].count === 1 && s.steps[3].button === 'middle' && s.steps[4].button === 'middle', s.steps.map((x) => [x.button, x.count]));
    await hands(true); await play(0); s = await ended();
    log = await hands();
    const presses = log.filter((e) => e.press === true), lets = log.filter((e) => e.press === false);
    check('the run makes them again, the selection and the typing too', !!s && s.last.ok === true && log.filter((e) => e.button === 'right' && e.count === 2).length === 1 && log.filter((e) => e.button === 'left' && e.count === 1).length === 2 && log.filter((e) => e.button === 'middle' && e.count === 1).length === 2 && presses.length === 1 && lets.length === 1 && lets[0].moves > 3 && log.some((e) => e.vk === VK.X && e.down), log.map((e) => e.button || e.key));

    await screen('c'); await hands(true); await play(0);
    s = await c.until((s) => s.mode === 'play' && s.play.at.gate === 'NOT FOUND' && s.bar.keys.skip, 20000);
    check('a step that is not there holds the run and the bar offers its answers', !!s && s.play.at.i === 0 && !!s.bar.keys.again && !!s.bar.keys.stop);
    let k = s.bar.keys.skip;
    await down(k[0] + 10, k[1] + 10, VK.L);
    s = await c.until((s) => s.mode === 'play' && s.play.at.gate === 'NOT FOUND' && s.play.at.i === 1, 20000);
    check('NEXT STEP on the bar passes it over, and the next one is held in turn', !!s);
    k = s.bar.keys.stop;
    await down(k[0] + 10, k[1] + 10, VK.L);
    s = await ended();
    check('STOP on the bar stops the run', !!s && s.last.ok === false && /stopped from the bar/.test(s.last.msg), s && s.last);
    s = await c.until((s) => s.mode === 'idle' && s.bar.keys && s.bar.keys.restart && !s.bar.keys.stop, 3000);
    check('after a run the bar stays a while, with RESTART on it', !!s);
    const tok1 = s.play.tok; k = s.bar.keys.restart;
    await down(k[0] + 10, k[1] + 10, VK.L);
    s = await c.until((s) => s.mode === 'play' && s.play.tok === tok1 + 1, 4000);
    check('RESTART on the bar asks for a new run', !!s);
    await key(VK.ESC);
    s = await ended();
    check('Esc stops a run', !!s && /stopped with Esc/.test(s.last.msg), s && s.last);
    await screen('a'); await play(2000); await sleep(500); await key(VK.F5);
    s = await ended();
    check('a function key calls a run off during its wait', !!s && s.last.ok === false && /stopped with F5/.test(s.last.msg), s && s.last);
    check('the function keys went to the program and to nobody else', (await c.sim('/sim/app')).length === 0, await c.sim('/sim/app'));

    await c.sim('/sim/wheel?fail=' + enc('the stand-in says no'));
    await rec(0); await sleep(300);
    s = await c.state();
    check('where the wheel cannot be listened to, the program says so', s.wheel.on === false && s.wheel.err === 'the stand-in says no');
    await wheel(900, 400, { dy: -120, n: 2 });
    await down(A.showall.x, A.showall.y); await sleep(300);
    s = await endRec();
    check('everything else is still recorded, and no turn of the wheel is', s.steps.length === 8 && s.steps[7].button === 'left');
    await sleep(400);
    check('once the recording is over the page still says the wheel was missed', (await c.state()).wheel.err === 'the stand-in says no' && /The last recording was made without the wheel: the stand-in says no/.test(await pg.locator('#huWheel').innerText()));
    await c.sim('/sim/wheel?fail=');
    await rec(0);
    s = await c.until((s) => s.wheel.on === true && s.wheel.err === '', 2000); await sleep(300);
    check('and stops saying so when the wheel is next listened to', !!s && (await pg.locator('#huWheel').innerText()) === '');
    await wheel(900, 400, { dy: -120 }); await sleep(300);
    s = await endRec();
    check('when it is heard again', s.steps.length === 9 && !!s.steps[8].wheel);

    check('the page raised no error of its own', pageErrors.length === 0, pageErrors.slice(0, 3));
  } finally {
    if (ctx) await ctx.close();
    sim.proc.kill(); await br.close();
  }
  const t = L.tally();
  console.log(`\n${t.pass} passed, ${t.fail} failed` + (t.fail ? ':\n  ' + t.fails.join('\n  ') : ''));
  if (t.fail) { console.log('--- program log (tail)\n' + sim.log().split('\n').slice(-40).join('\n')); process.exit(1); }
})().catch((e) => { console.error(e); process.exit(2); });
