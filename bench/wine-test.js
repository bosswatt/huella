// HUELLA r30, the real exe, under Wine on a virtual screen, with Notepad to work on. The mouse and the keys are pressed
// at the X server - as near to a hand as there is here - and two witnesses say what happened: a second program with a
// hook of its own on the mouse (witness.exe), and Notepad itself, asked which line stands at the top (probe.exe).
// For the overlay there is a third: the X server's own picture of the screen, taken from outside every program here -
// what another program photographing this screen would get - and probe.exe again, asked whose window is at a point.
// And for the names a fourth: palette.exe, a small window of buttons that print nothing and have names all the same -
// and, for HOVER, labels of Windows' own that come up under a pointer at rest.
// Run through run.sh, which sets all of that up:  ./run.sh <the source> wine
const L = require('./lib.js');
const { sleep, check } = L;
const { execFileSync, spawn } = require('child_process');
const WT = L.WORK;
const env = Object.assign({}, process.env, { DISPLAY: process.env.DISPLAY || ':98', WINEPREFIX: WT + '/prefix', WINEARCH: 'win64', WINEDEBUG: '-all' });
delete env.TMPDIR;
const X = (...a) => execFileSync('xdotool', a.map(String), { env });
const probe = (cmd) => {
  execFileSync('wine', ['probe.exe', 'probe.txt'].concat(cmd ? [cmd] : []), { cwd: WT, env, timeout: 30000, stdio: 'ignore' });
  const t = L.fs.readFileSync(WT + '/probe.txt', 'utf8'), m = t.match(/first=(\d+) lines=(\d+) rect=(-?\d+),(-?\d+),(-?\d+),(-?\d+) notch=(\d+)/);
  return m ? { first: +m[1], lines: +m[2], rect: [+m[3], +m[4], +m[5], +m[6]], notch: +m[7] } : { none: t };
};
// Notepad shut and opened again, over the same part of the screen. A program asks Windows how many lines a notch is
// worth when it starts - under Wine, at least, it does not hear of a change made after that.
const reopen = async () => {
  try { execFileSync('wine', ['taskkill', '/f', '/im', 'notepad.exe'], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); } catch (e) {}
  await sleep(1500);
  spawn('wine', ['notepad', 'long.txt'], { cwd: WT, env, detached: true, stdio: 'ignore' }).unref();
  await sleep(6000);
  return probe('place');
};
const witness = () => L.fs.readFileSync(WT + '/witness.log', 'utf8').trim().split('\n').slice(1).map((l) => { const p = l.split(' '); return { what: p[0], x: +p[1], y: +p[2], by: +p[3], injected: p[4] === '1' }; });

(async () => {
  const br = await L.browser();
  const c = L.client(9191);
  let ctx;
  try {
    await c.up();
    ctx = await br.newContext({ viewport: { width: 1300, height: 900 } });
    const pg = await ctx.newPage();
    const pageErrors = [];
    pg.on('pageerror', (e) => pageErrors.push(e.message));
    await pg.goto(c.base + '/');
    await sleep(1000);
    const allRead = (n) => c.until((s) => s.steps.length === n && s.steps.every((x) => x.keys || x.read), 20000);
    const ended = (ms = 40000) => c.until((s) => s.mode === 'idle' && s.last && (s.last.state === 'done' || s.last.state === 'stopped'), ms);

    console.log('\nTHE REAL EXE UNDER WINE');
    let s = await c.state();
    check('huella-r30.exe is up and sees the virtual screen', s.rev === 'r30' && s.screen[0] === 1280 && s.screen[1] === 800, [s.rev, s.screen]);
    await c.api('/api/clear', null);
    let p = probe('top');
    check('Notepad is there, at its first line', p.first === 0 && p.lines > 250, p);
    X('mousemove', 500, 300); await sleep(300);
    const w0 = witness().length;

    console.log('\nRECORDING, WITH A HAND ON THE MOUSE');
    await c.api('/api/rec?on=1&delay=0', null);
    s = await c.until((s) => s.mode === 'rec' && (s.wheel.on || s.wheel.err), 5000);
    check('Windows lets the program put its hook on the mouse', !!s && s.wheel.on === true && s.wheel.err === '', s && s.wheel);
    await sleep(700);
    X('click', '--repeat', 3, '--delay', 60, 5); await sleep(900);                 // the wheel, three notches toward the user
    const p1 = probe();
    check('the wheel still reaches Notepad while the program listens: the text has moved', p1.first > 0, p1);
    X('click', '--repeat', 2, '--delay', 60, 4); await sleep(900);                 // two notches back
    const p2 = probe();
    check('and moves back with it', p2.first < p1.first && p2.first > 0, [p1.first, p2.first]);
    X('mousemove', 600, 400); await sleep(250); X('click', 2); await sleep(500);   // the wheel pressed down
    X('mousemove', 500, 300); await sleep(250);
    X('keydown', 'ctrl'); await sleep(150); X('click', 5); await sleep(150); X('keyup', 'ctrl'); await sleep(900);   // Ctrl and the wheel
    X('mousemove', 300, 200); await sleep(250); X('click', 1); await sleep(500);   // a left click
    const p3 = probe();
    s = await allRead(5);
    check('five steps, all read', !!s, (await c.state()).steps.map((x) => x.wheel ? ['wheel', x.wheel.dy, x.mods] : x.keys ? ['keys', x.typed] : [x.button]));
    X('key', 'F5');
    s = await c.until((s) => s.mode === 'idle', 5000);
    check('a function key ends the recording', !!s);
    await sleep(200);
    s = await c.state();
    const st = s.steps;
    check('the hook is off again', s.wheel.on === false);
    check('1: three notches down are one turn, where the cursor stood', st[0].wheel && st[0].wheel.dy === -360 && st[0].wheel.n === 3 && st[0].x === 500 && st[0].y === 300, st[0]);
    check('1: with what stood under the cursor, and the window it was', !!st[0].what && /Notepad/.test(st[0].win), [st[0].what, st[0].win]);
    check('2: two notches up are the next', st[1].wheel && st[1].wheel.dy === 240 && st[1].wheel.n === 2, st[1].wheel);
    const lineH = st[0].wheel.px / p1.first;                                        // Notepad says how many lines it moved; the camera, how many pixels
    check('1, 2: the camera measured how far Notepad went for each: a whole number of pixels to the line, the same for both', Number.isInteger(lineH) && lineH >= 8 && lineH <= 40 && st[1].wheel.px === lineH * (p1.first - p2.first), [st[0].wheel.px, st[1].wheel.px, p1.first, p2.first]);
    check('3: the wheel pressed down is a middle click', st[2].button === 'middle' && st[2].count === 1 && st[2].x === 600 && st[2].y === 400 && !!st[2].what, st[2]);
    check('4: Ctrl and the wheel, with no typed step for the Ctrl', st[3].wheel && st[3].wheel.dy === -120 && JSON.stringify(st[3].mods) === '["ctrl"]' && !st.some((x) => x.keys), [st[3].wheel, st[3].mods]);
    check('5: a left click', st[4].button === 'left' && st[4].x === 300 && st[4].y === 200);
    let wit = witness().slice(w0);
    const short = (a) => a.map((e) => e.what + (e.by ? e.by : '')).join(' ');
    check('the other program on the mouse heard every bit of it too', short(wit) === 'wheel-120 wheel-120 wheel-120 wheel120 wheel120 mdown mup wheel-120 ldown lup' && wit.every((e) => !e.injected), short(wit));

    console.log('\nA RUN, WITH THE HANDS');
    // The recording's own left click left Notepad's caret blinking inside the very words that click is found by, and a
    // caret through a word changes how it reads. The caret is sent back to the first line, as it was when the recording
    // began: the run then starts from the screen the recording started from.
    X('key', 'ctrl+Home'); await sleep(300);
    p = probe('top');
    X('mousemove', 900, 700); await sleep(300);
    const w1 = witness().length;
    await c.api('/api/play?on=1&delay=0', null);
    s = await ended();
    check('the run goes to its end', !!s && s.last.ok === true && s.last.msg === 'RAN ALL 5 STEPS', s && s.last);
    await sleep(500);
    wit = witness().slice(w1);
    check('the hands made what the hand had made, in order', short(wit) === 'wheel-120 wheel-120 wheel-120 wheel120 wheel120 mdown mup wheel-120 ldown lup', short(wit));
    check('and Windows knows it was a program', wit.every((e) => e.injected));
    const wh = wit.filter((e) => /wheel/.test(e.what));
    check('the wheel was turned where it had been turned', wh.every((e) => Math.abs(e.x - 500) <= 1 && Math.abs(e.y - 300) <= 1), wh.map((e) => [e.x, e.y]));
    const md = wit.find((e) => e.what === 'mdown'), ld = wit.find((e) => e.what === 'ldown');
    check('the middle click and the left click landed on their things', Math.abs(md.x - 600) <= 2 && Math.abs(md.y - 400) <= 2 && Math.abs(ld.x - 300) <= 2 && Math.abs(ld.y - 200) <= 2, [md, ld]);
    const p4 = probe();
    check('Notepad ends up where the recording left it', p4.first === p3.first, [p3.first, p4.first]);
    const did = () => pg.evaluate(() => [...document.querySelectorAll('.hu-step')].map((e) => { const r = e.querySelector('.hu-r'); return r ? r.textContent : ''; }));
    let rr = await did();
    check('and the run says the page went as far as recorded, both times', rr[0] === 'WHEEL · ' + st[0].wheel.px + ' PX AS RECORDED' && rr[1] === 'WHEEL · ' + st[1].wheel.px + ' PX AS RECORDED', rr);

    console.log('\nA NOTCH THAT IS WORTH SOMETHING ELSE');
    // Windows is told to scroll one line for a notch where it scrolled three: the setting in the mouse's control
    // panel. The macro still says three notches. The page is to end where it ended all the same.
    probe('lines=1'); p = await reopen();
    check('Windows now scrolls one line to the notch, and Notepad has been opened afresh', p.notch === 1 && p.first === 0, p);
    X('mousemove', 900, 700); await sleep(300);
    const w3 = witness().length;
    await c.api('/api/play?on=1&delay=0', null);
    s = await ended(60000);
    await sleep(500);
    const p5 = probe(); rr = await did(); wit = witness().slice(w3);
    check('the run still ends with Notepad where the recording left it', !!s && s.last.ok === true && p5.first === p3.first, [p3.first, p5.first, s && s.last]);
    check('because the hands turned the wheel on until the page had gone as far', wit.filter((e) => e.what === 'wheel' && e.by < 0).length > 4 && /AS RECORDED · \d MORE TURN/.test(rr[0]), [short(wit), rr]);
    probe('lines=7'); p = await reopen();                                           // and now seven: a notch takes the page nearly as far as the whole turn did
    check('Windows now scrolls seven lines to the notch', p.notch === 7 && p.first === 0, p);
    X('mousemove', 900, 700); await sleep(300);
    const w4 = witness().length;
    await c.api('/api/play?on=1&delay=0', null);
    s = await ended(60000);
    await sleep(500);
    const p6 = probe(); rr = await did(); wit = witness().slice(w4);
    check('the run ends with Notepad where the recording left it again', !!s && s.last.ok === true && p6.first === p3.first, [p3.first, p6.first, s && s.last]);
    check('because the hands turned the wheel back, by less than a notch at a time', wit.some((e) => e.what === 'wheel' && e.by > 0 && e.by < 120) && /AS RECORDED · \d MORE TURN/.test(rr[0]), [short(wit), rr]);
    probe('lines=3'); p = await reopen();
    check('Windows scrolls three lines to the notch again', p.notch === 3 && p.first === 0, p);

    const p7 = probe();
    console.log('\nA SECOND RECORDING, AND A BUSY MOUSE');
    await c.api('/api/rec?on=1&delay=0', null);
    s = await c.until((s) => s.mode === 'rec' && s.wheel.on, 5000);
    check('the hook goes on again for the next recording', !!s && s.wheel.err === '');
    await sleep(500);
    const t0 = Date.now();
    for (let i = 0; i < 150; i++) X('mousemove', 200 + (i * 5) % 700, 150 + (i * 7) % 400);      // the mouse on the move, as a hand moves it
    const moved = Date.now() - t0;
    X('mousemove', 500, 300); await sleep(400);
    X('click', '--repeat', 4, '--delay', 40, 5); await sleep(700);
    X('click', '--repeat', 4, '--delay', 40, 4); await sleep(700);
    s = await allRead(7);
    check('with the mouse on the move all the while, the wheel is still heard, move for move', !!s && s.steps[5].wheel.dy === -480 && s.steps[5].wheel.n === 4 && s.steps[6].wheel.dy === 480 && s.steps[6].wheel.n === 4, (await c.state()).steps.slice(5).map((x) => x.wheel));
    check('and the cursor was not held up: 150 moves took no longer than they take with no hook on', moved < 4000, moved);
    X('key', 'F5');
    s = await c.until((s) => s.mode === 'idle' && s.wheel.on === false, 5000);
    check('and comes off again', !!s);
    check('Notepad is back where it was', probe().first === p7.first, [probe().first, p7.first]);

    console.log('\nWHILE NOTHING IS ON');
    const tok = (await c.state()).play.tok, w2 = witness().length;
    X('mousemove', 600, 400); await sleep(250); X('click', 2); await sleep(300); X('click', 5); await sleep(700);
    s = await c.state();
    wit = witness().slice(w2);
    check('a click of the wheel starts no run, and nothing is kept', s.mode === 'idle' && s.play.tok === tok && s.steps.length === 7);
    check('the hand’s mouse is still heard by the other program', short(wit) === 'mdown mup wheel-120' && wit.every((e) => !e.injected), short(wit));
    console.log('\nTHE OVERLAY, ON A REAL SCREEN');
    // The overlay's window is made, cut to shape and drawn by the same calls to Windows as on the real thing, and the
    // camera photographs a screen that really has it on it.
    const shot = (name) => execFileSync('import', ['-window', 'root', WT + '/' + name], { env });
    const pixel = (name, x, y) => { const m = execFileSync('convert', [WT + '/' + name, '-crop', `1x1+${x}+${y}`, '-depth', '8', 'txt:-'], { env }).toString().match(/\((\d+),(\d+),(\d+)/); return m ? [+m[1], +m[2], +m[3]] : []; };
    const whose = (pts) => { execFileSync('wine', ['probe.exe', 'probe.txt', 'at=' + pts.map((q) => q.join(',')).join(';')], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); return L.fs.readFileSync(WT + '/probe.txt', 'utf8').trim().split('\n'); };
    const frameOf = () => { execFileSync('wine', ['probe.exe', 'probe.txt', 'win=HUELLA overlay'], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); const m = L.fs.readFileSync(WT + '/probe.txt', 'utf8').match(/window=(\d+) rect=(-?\d+),(-?\d+),(-?\d+),(-?\d+) nonrude=(\d+)/); return m && +m[1] ? { x: +m[2], y: +m[3], w: m[4] - m[2], h: m[5] - m[3], nonrude: +m[6] } : null; };
    const screen = async () => (await c.state()).screen;
    const over = async () => (await c.api('/api/overlay')).body;
    const own = (x, y) => pg.evaluate(([x, y]) => { const v = window.HUELLA.view(), i = (y * v.W + x) * 4; return [v.rgba[i], v.rgba[i + 1], v.rgba[i + 2]]; }, [x, y]);
    const eq = (a, b) => a.length === 3 && b.length === 3 && a.every((v, i) => v === b[i]);
    // every zone of the newest reading has its mark standing, and has had for a moment: the screen has come to rest. (Notepad's
    // caret may go on blinking: that is read each time, and takes no mark down.)
    const settled = async (ms = 20000) => { const end = Date.now() + ms; let was = ''; for (;;) { await sleep(500); const o = await over(), now = o.marks.map((m) => m.text).join(' '); if (o.boxes >= 20 && o.live === o.boxes && now === was) return o; if (Date.now() > end) return null; was = now; } };
    const quiet = async (ms) => { const a = await pg.evaluate(() => window.HUELLA.read()); await sleep(ms); return (await pg.evaluate(() => window.HUELLA.read())).n - a.n; };
    const status = () => pg.evaluate(() => { const z = window.HUELLA.view().zones.find((z) => /^Ln \d+, ?Col \d+/.test(z.text || '')); return z ? z.text : ''; });
    const RED = [0xB3, 0x26, 0x1E];                                                 // LINCE's colour for print
    // A watch on the reader, from here to the end: does it ever read the overlay's own print? Print that is two numbers
    // and a comma, anywhere; or print with a figure in it just where one of the overlay's plates stands, or its legend
    // - the half of a number, cut at its comma. (Notepad's own page has figures on it: where they stand matters.)
    await pg.evaluate(() => {
      window.__own = 0;
      let own = [];
      setInterval(async () => { try { const o = await (await fetch('/api/overlay', { headers: { 'X-Huella': window.HUELLA.token } })).json(); own = o.marks.filter((m) => m.live && m.tag[2] > 0).map((m) => m.tag).concat(o.key && o.key.live ? [o.key.rect] : []); } catch (e) {} }, 100);
      setInterval(() => { const v = window.HUELLA.view(); if (v && v.zones.some((z) => /^\d{1,5},\d{1,5}(\s|$)/.test(z.text || '') || (/\d/.test(z.text || '') && own.some((r) => z.x >= r[0] && z.x < r[0] + r[2] && z.y >= r[1] && z.y < r[1] + r[3])))) window.__own++; }, 40);
    });
    const helpers = () => { try { return +execFileSync('pgrep', ['-fc', 'huella.exe -names'], { env }).toString().trim(); } catch (e) { return 0; } };
    const none = helpers();                                                         // nothing has been asked what it is called yet
    X('mousemove', 1200, 730); await sleep(300);
    shot('overlay-0.png');
    await c.api('/api/overlay?on=1', null);
    s = await c.until((s) => s.overlay.on && s.overlay.stand && s.overlay.live >= 20 && s.overlay.seen !== null, 20000);
    check('switched on, the real exe boxes what the reader finds on the screen', !!s && s.overlay.err === '' && s.camera === 'ok' && s.mode === 'idle', s && s.overlay);
    let o = await settled();
    const reads = await quiet(2500);
    check('and with the screen still, it stops reading: nothing of the overlay comes back to the reader', !!o && reads === 0 && await pg.evaluate(() => window.__own) === 0, [o && o.live, reads, await pg.evaluate(() => window.__own)]);
    shot('overlay-1.png');
    let line = o && o.marks.find((m) => m.live && m.type === 'text' && m.tag[2] > 0 && m.box[2] - m.box[0] > 300 && m.y > 120 && m.y < 600);
    check('a line of Notepad’s print has its box, and its number: the middle of the box', !!line && line.text === line.x + ',' + line.y && line.x === Math.round((line.box[0] + line.box[2] + 1) / 2), line);
    const ring = [line.x, line.box[1] - 2], plate = [line.tag[0] + 1, line.tag[1] + 1];
    check('the X server’s picture of the screen - what another program would photograph - has the box in it, and the number', eq(pixel('overlay-1.png', ...ring), RED) && eq(pixel('overlay-1.png', ...plate), RED) && !eq(pixel('overlay-0.png', ...ring), RED), [pixel('overlay-1.png', ...ring), pixel('overlay-1.png', ...plate), pixel('overlay-0.png', ...ring)]);
    s = await c.state();
    check('this program’s camera had them in its picture too', s.overlay.seen === true, s.overlay.seen);
    check('and the frame its reader was handed has the screen as it was without them', eq(await own(...ring), pixel('overlay-0.png', ...ring)) && eq(await own(...plate), pixel('overlay-0.png', ...plate)), [await own(...ring), await own(...plate)]);
    check('the point the number names is left clear, on the screen itself', eq(pixel('overlay-1.png', line.x, line.y), pixel('overlay-0.png', line.x, line.y)));
    let w = whose([[line.x, line.y], plate, ring]);
    check('the overlay starts as the kind of window every click goes through: Windows says even a click on a number, or on the line of a box, is Notepad’s', w.length === 3 && w.every((t) => /Notepad/.test(t) && !/HUELLA/.test(t)), w);
    let fr = frameOf(), scr = await screen();
    check('its window stops a row short of covering the screen, and carries the mark that tells the taskbar it is no program run full screen', !!fr && fr.x === 0 && fr.y === 0 && fr.w === scr[0] && fr.h === scr[1] - 1 && fr.nonrude === 1, [fr, scr]);
    const st0 = await status(), w5 = witness().length;
    X('mousemove', line.x, line.y); await sleep(250); X('click', 1); await sleep(1200);
    const st1 = await status();
    wit = witness().slice(w5);
    check('a hand’s click on the point a number names is a click in Notepad: its caret goes there, as its own status line says', short(wit) === 'ldown lup' && /^Ln \d+/.test(st1) && st1 !== st0, [short(wit), st0, st1]);
    X('key', 'ctrl+Home'); await sleep(400);
    X('mousemove', 500, 300); await sleep(300);
    o = await settled();
    const before = o ? o.marks.filter((m) => m.live).map((m) => m.text).join(' ') : '';
    let least = o ? o.live : 0;
    const p8 = probe();
    X('click', '--repeat', 3, '--delay', 60, 5);                                    // the wheel, three notches, wherever the cursor happens to stand among the marks
    for (const end = Date.now() + 1500; Date.now() < end; await sleep(20)) least = Math.min(least, (await c.state()).overlay.live);
    const p9 = probe();
    check('the wheel goes through it too: Notepad’s text moves', p9.first > p8.first, [p8.first, p9.first]);
    check('and the marks over the text come down as it moves', !!o && least < o.live - 10, [o && o.live, least]);
    o = await settled();
    const after = o ? o.marks.filter((m) => m.live).map((m) => m.text).join(' ') : '';
    shot('overlay-2.png');
    line = o && o.marks.find((m) => m.live && m.type === 'text' && m.tag[2] > 0 && m.box[2] - m.box[0] > 300 && m.y > 120 && m.y < 600);
    check('and go up again on the lines as they stand now', !!o && !!line && after !== before && eq(pixel('overlay-2.png', line.x, line.box[1] - 2), RED) && !eq(await own(line.x, line.box[1] - 2), RED), [o && o.live, line && line.text]);
    check('through all of that the reader never read one of the overlay’s own numbers', await pg.evaluate(() => window.__own) === 0, await pg.evaluate(() => window.__own));

    // The mouse on the move. Carried along a line at the X server a little at a time, as a hand carries it - for so
    // long, and not waited for - and, before that, set down in one go, as a program places it.
    const carry = (x0, y0, x1, ms) => { const a = [], n = Math.round(ms / 25); for (let i = 0; i <= n; i++) a.push('mousemove', Math.round(x0 + (x1 - x0) * i / n), y0 + i % 2, 'sleep', '0.025'); const h = spawn('xdotool', a.map(String), { env, stdio: 'ignore' }); return new Promise((ok) => h.on('exit', ok)); };
    const rg = [line.x, line.box[1] - 2];
    X('mousemove', 640, 400); await sleep(150);
    shot('overlay-7.png');
    s = await c.state();
    check('a pointer set down in one go - the way a program places it - leaves the overlay on the screen', eq(pixel('overlay-7.png', ...rg), RED) && s.overlay.shut === false, [pixel('overlay-7.png', ...rg), s.overlay.shut]);
    let hand = carry(640, 400, 340, 1800);
    await sleep(500);
    shot('overlay-8.png');
    s = await c.state(); o = await over();
    await hand;
    check('a mouse carried across the real screen has the overlay off it: another program’s picture of the screen has no mark in it', !eq(pixel('overlay-8.png', ...rg), RED) && !eq(pixel('overlay-8.png', line.tag[0] + 1, line.tag[1] + 1), RED) && s.overlay.shut === true, [pixel('overlay-8.png', ...rg), s.overlay.shut]);
    check('with every mark kept all the while', !!o && o.live >= 20 && o.live >= o.boxes - 1, o && [o.live, o.boxes]);
    await sleep(900);
    shot('overlay-9.png');
    s = await c.state();
    check('and has it back, as it was, when the mouse has come to rest', eq(pixel('overlay-9.png', ...rg), RED) && eq(pixel('overlay-9.png', line.tag[0] + 1, line.tag[1] + 1), RED) && s.overlay.shut === false && await pg.evaluate(() => window.__own) === 0, [pixel('overlay-9.png', ...rg), s.overlay.shut]);

    await c.api('/api/overlay?solid=1', null);                                      // the other kind of window: an ordinary one
    s = await c.until((s) => s.overlay.solid === true, 3000);
    await sleep(600);
    o = await settled();
    shot('overlay-6.png');
    line = o && o.marks.find((m) => m.live && m.type === 'text' && m.tag[2] > 0 && m.box[2] - m.box[0] > 300 && m.y > 120 && m.y < 600);
    if (!o) { const q = await over(); console.log('   not settled:', JSON.stringify({ boxes: q.boxes, live: q.live, named: q.named, shut: q.shut, err: q.err, quit: q.quit, seen: q.seen, table: q.table, down: q.marks.filter((m) => !m.live).map((m) => m.text + ' ' + m.type).slice(0, 12) })); await sleep(1500); const r = await over(); console.log('   and then:   ', JSON.stringify({ boxes: r.boxes, live: r.live, down: r.marks.filter((m) => !m.live).map((m) => m.text + ' ' + m.type).slice(0, 12) })); }
    check('asked for the kind that is in every screenshot, the same marks are on the screen', !!s && !!line && eq(pixel('overlay-6.png', line.x, line.box[1] - 2), RED) && eq(pixel('overlay-6.png', line.tag[0] + 1, line.tag[1] + 1), RED) && !eq(await own(line.x, line.box[1] - 2), RED), line && line.text);
    w = whose([[line.x, line.y], [line.tag[0] + 1, line.tag[1] + 1], [line.x, line.box[1] - 2]]);
    check('now a click on a number, or on the line of a box, stops at the overlay: a window like any other', w.length === 3 && /HUELLA overlay/.test(w[1]) && /HUELLA overlay/.test(w[2]), w);
    check('but a click on the point a number names still goes to Notepad: no window of the overlay’s is there', /Notepad/.test(w[0]) && !/HUELLA/.test(w[0]), w);
    fr = frameOf(); scr = await screen();
    check('this kind of window, too, stops a row short of the screen and carries the mark', !!fr && fr.x === 0 && fr.y === 0 && fr.w === scr[0] && fr.h === scr[1] - 1 && fr.nonrude === 1, [fr, scr]);
    check('and still the reader reads none of it', await pg.evaluate(() => window.__own) === 0 && (await c.state()).overlay.quit === '', await pg.evaluate(() => window.__own));
    hand = carry(640, 400, 140, 5000);
    await sleep(600);
    w = whose([[line.x, line.box[1] - 2]]);
    s = await c.state();
    await hand;
    check('with the mouse on the move even this kind is out of its way: a click on what was the line of a box is Notepad’s', w.length === 1 && /Notepad/.test(w[0]) && !/HUELLA/.test(w[0]) && s.overlay.shut === true, [w, s.overlay.shut]);
    await sleep(900);
    await c.api('/api/rec?on=1&delay=0', null);
    s = await c.until((s) => s.mode === 'rec' && (s.wheel.on || s.wheel.err), 5000);
    await sleep(700);
    shot('overlay-3.png');
    check('a recording begins: the overlay is off the real screen', !!s && !eq(pixel('overlay-3.png', line.x, line.box[1] - 2), RED) && (await over()).live === 0, pixel('overlay-3.png', line.x, line.box[1] - 2));
    X('key', 'F5');
    s = await c.until((s) => s.mode === 'idle' && s.overlay.stand && s.overlay.live >= 20, 15000);
    o = await settled();
    shot('overlay-4.png');
    line = o && o.marks.find((m) => m.live && m.type === 'text' && m.tag[2] > 0 && m.box[2] - m.box[0] > 300 && m.y > 120 && m.y < 600);
    check('and is back on it when the recording ends', !!s && !!line && eq(pixel('overlay-4.png', line.x, line.box[1] - 2), RED), line && line.text);
    await c.api('/api/overlay?on=0', null);
    s = await c.until((s) => s.overlay.on === false && s.camera === 'off', 5000);
    await sleep(500);
    shot('overlay-5.png');
    check('switched off, nothing of it is left on the screen, and the camera is off', !!s && !eq(pixel('overlay-5.png', line.x, line.box[1] - 2), RED) && !eq(pixel('overlay-5.png', line.tag[0] + 1, line.tag[1] + 1), RED));

    console.log('\nTHE HALO, ON A REAL SCREEN');
    // The halo's three windows are made, set down and moved by the same calls to Windows as on the real thing, and its
    // keys are taken the same way. Wine cannot leave a window out of pictures of the screen: so here the halo is the
    // plainer thing it is on an old Windows - in every picture, reading nothing, standing aside for a recording - and
    // that it is in the X server's picture is how this test sees it at all. Notepad says what reached it: Return adds
    // a line to it, and it can be asked how many lines it has.
    const INK = [0x1A, 0x1A, 0x1A];
    // r29: a corner asks, and the same corner again puts the halo away. The real pointer is put in the top left one.
    const cornerX = async () => { X('mousemove', 640, 400); await sleep(150); X('mousemove', 0, 0); await sleep(350); };
    const haloUp = () => c.until((s) => s.halo.up && s.halo.ring[2] > 0 && s.halo.plate[2] > 0, 4000);
    const haloGone = () => c.until((s) => !s.halo.up, 4000);
    X('mousemove', 500, 300); await sleep(200); X('click', 1); await sleep(500);   // Notepad has the keyboard
    const lines0 = probe().lines;
    X('mousemove', 700, 500); await sleep(400);
    s = await c.state();
    check('the corners are listened for, the halo is not up, and this is a "Windows" that cannot leave it out of pictures', s.halo.on === true && s.halo.up === false && s.halo.blind === true && s.halo.err === '', s.halo);
    shot('halo-0.png');
    await cornerX();
    s = await haloUp();
    check('the real pointer in the top left corner of the real screen: the halo is up', !!s, (await c.state()).halo);
    check('its keys whole, in the corner it was asked for from', !!s && s.halo.plate[0] >= 0 && s.halo.plate[1] >= 0 && s.halo.plate[0] + s.halo.plate[2] <= 1280 && s.halo.plate[1] + s.halo.plate[3] <= 800, s && s.halo.plate);
    check('Windows handed over every key it takes', !!s && s.halo.missed === 0, s && s.halo.missed);
    X('mousemove', 700, 500);
    s = await c.until((s) => s.halo.up && s.halo.ptr[0] === 700 && s.halo.ring[0] + (s.halo.ring[2] - 1) / 2 === 700 && s.halo.plate[0] + s.halo.anchor[0] === 700 && s.halo.hub === '700,500', 4000);
    check('it goes where the real pointer goes, and says where that is', !!s, (await c.state()).halo);
    await sleep(500);
    shot('halo-1.png');
    const rp = s ? [700 + s.halo.radius, 500] : [0, 0];                              // a point of the ring; and one on the key at five: R
    const kp = s ? [s.halo.plate[0] + s.halo.anchor[0] + Math.round(s.halo.radius * 0.6) + 12, s.halo.plate[1] + s.halo.anchor[1] + Math.round(s.halo.radius * 1.0) + 12] : [0, 0];
    check('its ring is on the real screen - in the X server’s picture, in ink, where there was none before', eq(pixel('halo-1.png', ...rp), INK) && !eq(pixel('halo-0.png', ...rp), INK), [pixel('halo-1.png', ...rp), pixel('halo-0.png', ...rp)]);
    check('and the middle of the ring is the screen as it was', eq(pixel('halo-1.png', 706, 506), pixel('halo-0.png', 706, 506)), [pixel('halo-1.png', 706, 506), pixel('halo-0.png', 706, 506)]);
    check('and so is its first key, at five by the clock: 1, white on ink', eq(pixel('halo-1.png', ...kp), INK) || eq(pixel('halo-1.png', ...kp), [255, 255, 255]), [kp, pixel('halo-1.png', ...kp)]);
    let under = whose([rp, kp, [700, 500]]);
    check('a click on the ring, or on a key, would go to the window under it: the halo takes none', under.length === 3 && under.every((l) => !/HUELLA/.test(l)), under);
    X('key', 'Return'); await sleep(600);
    s = await haloGone();
    check('Return is not on the halo: the halo is away', !!s);
    check('and Return went no further: Notepad has as many lines as it had', probe().lines === lines0, [lines0, probe().lines]);
    await sleep(400);
    shot('halo-2.png');
    check('nothing of the halo is left on the real screen', eq(pixel('halo-2.png', ...rp), pixel('halo-0.png', ...rp)), [pixel('halo-2.png', ...rp), pixel('halo-0.png', ...rp)]);
    X('key', 'Return'); await sleep(600);
    check('with the halo away the keyboard is given back: Return reaches Notepad', probe().lines === lines0 + 1, [lines0, probe().lines]);
    X('key', 'BackSpace'); await sleep(500);
    check('(and is taken out again)', probe().lines === lines0, probe().lines);
    await cornerX(); await haloUp();
    X('key', '4');
    s = await c.until((s) => s.halo.up && /^NOTHING TO SEND YET/.test(s.halo.hub), 4000);
    check('4 on the real keyboard, with nothing to send yet: the halo says so, and stays', !!s, (await c.state()).halo.hub);
    const n0 = (await c.state()).steps.length, r0 = (await c.state()).kit.routines.length;
    X('key', '2');
    s = await c.until((s) => s.mode === 'rec', 4000);
    check('2 on the real keyboard: a routine is being locked - and the halo, which the camera here cannot be kept from, stands aside for it', !!s && s.halo.up === false && s.kit.lock.on === true && s.halo.aside === false, s && [s.mode, s.halo.up, s.kit.lock]);
    await sleep(600);
    X('key', 'F5');
    s = await c.until((s) => s.mode === 'idle', 4000);
    await sleep(300); s = await c.state();
    check('a function key ends it, and nothing was locked: neither 2 nor 4 was typed into a routine, into the macro, or into Notepad', s.kit.routines.length === r0 && s.steps.length === n0 && s.halo.up === false && probe().lines === lines0, [s.kit.routines, s.steps.length, n0]);
    // Wine's table of keys is slow: the ears find a key down some time after Windows has handed it over, more often
    // than not. That is the order in which r27 first let the key that began a recording into it - so it is asked for
    // many times.
    const stray = [];
    for (let i = 0; i < 6 && !stray.length; i++) {
      await sleep(250);
      await cornerX();
      if (!(await haloUp())) { stray.push('the halo did not come up'); break; }
      X('key', '2');
      s = await c.until((s) => s.mode === 'rec', 4000);
      await sleep(300 + 60 * i);
      X('key', 'F5');
      s = await c.until((s) => s.mode === 'idle', 4000);
      await sleep(250); s = await c.state();
      if (s.mode !== 'idle' || s.kit.routines.length !== r0 || s.steps.length !== n0 || s.halo.up) stray.push(s.kit.routines.slice(r0).map((r) => r.lines));
    }
    check('and six times more: the 2 that begins a LOCK is never in it, however late the ears hear of it', stray.length === 0 && probe().lines === lines0, stray);
    await cornerX(); await haloUp();
    await cornerX();
    s = await haloGone();
    check('the same corner again puts it away', !!s);
    // Any of the four, since r29. For two seconds after one has been answered the other three are not heard - so
    // each is come to after that; the same one is heard at once.
    const four = { 'top right': [1279, 0], 'bottom left': [0, 799], 'bottom right': [1279, 799], 'top left': [0, 0] }, fourSaw = [];
    for (const k of Object.keys(four)) {
      X('mousemove', 640, 400); await sleep(2200);
      X('mousemove', ...four[k]);
      const u = await haloUp();
      const whole = !!u && u.halo.plate[0] >= 0 && u.halo.plate[1] >= 0 && u.halo.plate[0] + u.halo.plate[2] <= 1280 && u.halo.plate[1] + u.halo.plate[3] <= 800 && u.halo.keys.length === 4;
      if (k === 'bottom right') { await sleep(400); shot('halo-corner.png'); }
      X('mousemove', 640, 400); await sleep(250);
      const stays = (await c.state()).halo.up === true;
      X('mousemove', ...four[k]);
      const g = await haloGone();
      fourSaw.push([k, !!u, whole, stays, !!g]);
    }
    check('each of the four corners of the real screen puts the halo up, its four keys whole on the screen; it stays when the pointer leaves; and the same corner again puts it away', fourSaw.every((f) => f.slice(1).every(Boolean)), fourSaw);
    X('mousemove', 640, 400); await sleep(2200);
    X('mousemove', 0, 0); await sleep(250); X('mousemove', 640, 400); await sleep(120); X('mousemove', 1279, 799); await sleep(500);
    s = await c.state();
    check('the move of r27 and r28 - the top left corner, then the bottom right one - still asks, and once: so soon after the first, the second corner is not heard', s.halo.up === true, s.halo.up);
    X('key', 'Escape'); await haloGone();
    X('mousemove', 640, 400); await sleep(2200);
    X('mousemove', 1279, 0);
    await haloUp(); await sleep(250);
    X('click', 1);
    s = await haloGone();
    check('a real click in the corner the halo has just come up for puts it away: the hand came for what is in that corner', !!s);
    X('mousemove', 640, 400); await sleep(2200);
    X('mousemove', 0, 0);
    await haloUp();
    X('mousemove', 500, 300); await sleep(300); X('click', 1); await sleep(600);     // (and Notepad has the keyboard again)
    s = await c.state();
    check('a real click anywhere else leaves it up: the halo takes no click, and none puts it away', s.halo.up === true && s.mode === 'idle', [s.halo.up, s.mode]);
    X('key', 'Escape'); await haloGone();
    check('nothing of all that was typed or recorded', probe().lines === lines0 && (await c.state()).steps.length === n0, [probe().lines, lines0]);
    s = await c.until((s) => s.camera === 'off' && s.mode === 'idle', 5000);
    X('mousemove', 1200, 730); await sleep(300);

    console.log('\nWHAT THE SOFTWARE CALLS THEM, ON A REAL SCREEN');
    // palette.exe: a small window of Windows' own buttons, four of them squares of colour that print nothing. Each
    // has a name Windows can be asked for. The asking is done as on the real thing: by a second copy of the exe,
    // through Windows' accessibility layer - Wine's own, here.
    await c.api('/api/overlay?solid=0', null);
    spawn('wine', ['palette.exe'], { cwd: WT, env, detached: true, stdio: 'ignore' }).unref();
    await sleep(3000);
    X('mousemove', 1200, 730); await sleep(400);
    shot('names-0.png');
    await c.api('/api/overlay?on=1', null);
    s = await c.until((s) => s.overlay.on && s.overlay.live >= 20 && s.overlay.named >= 4, 30000);
    o = await settled();
    const sw = { Black: [795, 639], Red: [835, 639], Lavender: [875, 639], Gold: [915, 639] }, PURPLE = [0x6D, 0x28, 0xD9];
    const mark = (p) => o && o.marks.find((m) => Math.abs(m.x - p[0]) <= 3 && Math.abs(m.y - p[1]) <= 3);
    check('a square of colour that prints nothing is given the name Windows has for it', !!s && s.overlay.nameless === '' && Object.keys(sw).every((k) => mark(sw[k]) && mark(sw[k]).type === 'swatch' && mark(sw[k]).name === k), o && Object.keys(sw).map((k) => mark(sw[k]) && mark(sw[k]).name));
    check('it was a second copy of the exe that asked, started when the overlay first had something to ask: HUELLA itself waits on no other program', none === 0 && helpers() === 1, [none, helpers()]);
    const apply = o && o.marks.find((m) => m.type === 'button' && Math.abs(m.x - 1046) <= 6 && Math.abs(m.y - 582) <= 6);
    check('a button that prints its own name is not asked after', !!apply && apply.name === '' && o.marks.filter((m) => m.name).length <= 6, apply);
    shot('names-1.png');
    const said = o ? o.marks.filter((m) => m.name && m.tag[2] > 0 && m.says === m.text + ' ' + m.name) : [];
    check('the name is on the real screen, after the number, where there was room for both', said.length >= 2 && said.every((m) => eq(pixel('names-1.png', m.tag[0] + 1, m.tag[1] + 1), PURPLE) && !eq(pixel('names-0.png', m.tag[0] + 1, m.tag[1] + 1), PURPLE)), said.map((m) => m.says));
    // which of the palette's marks have their number (Notepad's caret blinks, and is a zone when it shows: the marks by it are left out of this)
    const numbered = (o) => o.marks.filter((m) => m.x > 761 && m.x < 1139 && m.y > 541 && m.y < 679).map((m) => m.text + (m.tag[2] > 0 ? ' #' : ' -')).sort().join('|');
    const withNames = o ? numbered(o) : '';
    await c.api('/api/overlay?names=0', null);
    s = await c.until((s) => s.overlay.names === false && s.overlay.named === 0, 5000);
    o = await settled();
    check('with the names off, the same marks have their numbers: no name cost one', !!s && !!o && withNames.split('|').length >= 6 && numbered(o) === withNames && o.marks.every((m) => m.says === (m.tag[2] > 0 ? m.text : '')), o && [numbered(o), withNames]);
    await c.api('/api/overlay?names=1&legend=1', null);
    s = await c.until((s) => s.overlay.named >= 4 && s.overlay.legend === 1 && s.overlay.table === 'up', 15000);
    o = await settled();
    const lg = o && o.key, R = lg ? lg.rect : [0, 0, 0, 0];
    shot('names-2.png');
    check('the legend lists them, each with the number that clicks it, where the screen is empty', !!s && !!lg && lg.live && Object.keys(sw).every((k) => lg.rows.some((r) => r.name === k && Math.abs(r.x - sw[k][0]) <= 3 && Math.abs(r.y - sw[k][1]) <= 3))
      && o.marks.every((m) => !(m.x >= R[0] && m.x < R[0] + R[2] && m.y >= R[1] && m.y < R[1] + R[3])), lg);
    check('it is in the X server’s picture of the screen, and not in the frame the reader is handed', eq(pixel('names-2.png', R[0] + 2, R[1] + 2), [0xF5, 0xF5, 0xF0]) && !eq(pixel('names-0.png', R[0] + 2, R[1] + 2), [0xF5, 0xF5, 0xF0]) && eq(await own(R[0] + 2, R[1] + 2), pixel('names-0.png', R[0] + 2, R[1] + 2)), [pixel('names-2.png', R[0] + 2, R[1] + 2), await own(R[0] + 2, R[1] + 2)]);
    w = whose([[R[0] + 10, R[1] + 10]]);
    check('a click on it goes through it, like a click on any mark', w.length === 1 && !/HUELLA/.test(w[0]), w);
    X('mousemove', 1210, 735);                                                      // the pointer set down somewhere else: one move
    s = await c.until((s) => s.overlay.table === 'aside', 1500, 15);
    const aside = !!s;
    s = await c.until((s) => s.overlay.table === 'up', 5000);
    await sleep(300);
    shot('names-3.png');
    check('the mouse moved, it steps aside for a moment and is back', aside && !!s && eq(pixel('names-3.png', R[0] + 2, R[1] + 2), [0xF5, 0xF5, 0xF0]), [aside, pixel('names-3.png', R[0] + 2, R[1] + 2)]);
    check('and the reader read none of it', await pg.evaluate(() => window.__own) === 0 && (await c.state()).overlay.quit === '', await pg.evaluate(() => window.__own));
    await c.api('/api/overlay?on=0&legend=0', null);
    s = await c.until((s) => s.overlay.on === false && s.camera === 'off', 5000);
    try { execFileSync('wine', ['taskkill', '/f', '/im', 'palette.exe'], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); } catch (e) {}
    await sleep(800);
    shot('names-4.png');
    check('switched off, nothing of it is left on the screen', !!s && !eq(pixel('names-4.png', R[0] + 2, R[1] + 2), [0xF5, 0xF5, 0xF0]) && said.every((m) => !eq(pixel('names-4.png', m.tag[0] + 1, m.tag[1] + 1), PURPLE)));

    console.log('\nA PROGRAM THAT HAS STOPPED ANSWERING');
    // Two more of those windows, each where none has stood before: one as it was, and one that, once it has drawn
    // itself, answers nothing more. Whoever asks that one what its parts are called waits for good - the helper does.
    spawn('wine', ['palette.exe', 'at=700,560'], { cwd: WT, env, detached: true, stdio: 'ignore' }).unref();
    spawn('wine', ['palette.exe', 'deaf', 'at=300,630'], { cwd: WT, env, detached: true, stdio: 'ignore' }).unref();
    await sleep(7000);
    X('mousemove', 1200, 730); await sleep(400);
    const said0 = L.fs.readFileSync(WT + '/huella.log', 'utf8').length;
    await c.api('/api/overlay?on=1', null);
    let worst = 0, got = null;
    for (const end = Date.now() + 45000; Date.now() < end; await sleep(100)) { const t = Date.now(), q = await c.state(); worst = Math.max(worst, Date.now() - t); if (q.overlay.live >= 20 && q.overlay.named >= 4) { got = q; break; } }
    o = await settled();
    const well = { Black: [735, 659], Red: [775, 659], Lavender: [815, 659], Gold: [855, 659] }, ill = [[335, 729], [375, 729], [415, 729], [455, 729]];
    check('the program that answers has its names', !!got && !!o && Object.keys(well).every((k) => mark(well[k]) && mark(well[k]).name === k), o && Object.keys(well).map((k) => mark(well[k]) && mark(well[k]).name));
    check('the one that does not is left alone: its things are boxed and numbered, and have no names', !!o && ill.every((q) => mark(q) && mark(q).type === 'swatch' && mark(q).name === '') && ill.filter((q) => mark(q).tag[2] > 0).length >= 2, o && ill.map((q) => mark(q) && [mark(q).says, mark(q).name]));
    check('HUELLA waited on neither: it answered the page at once all the while, and has nothing to complain of', worst < 1500 && !!got && got.overlay.nameless === '' && (await c.state()).overlay.quit === '', [worst, got && got.overlay.nameless]);
    const told = L.fs.readFileSync(WT + '/huella.log', 'utf8').slice(said0);
    check('it says, in its own window, that a program did not answer and is not asked again for a while', (told.match(/did not say in time what its parts are called/g) || []).length === 1, told.split('\n').filter((l) => /names|say in time/.test(l)));
    check('the helper that was left waiting has been stopped, and another does the asking', helpers() === 1, helpers());
    shot('names-5.png');
    await c.api('/api/overlay?on=0', null);
    s = await c.until((s) => s.overlay.on === false && s.camera === 'off', 5000);
    try { execFileSync('wine', ['taskkill', '/f', '/im', 'palette.exe'], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); } catch (e) {}
    try { execFileSync('pkill', ['-9', '-f', 'palette.exe deaf'], { env }); } catch (e) {}       // the one that answers nothing does not answer that either: it is stopped from outside
    await sleep(2000);

    console.log('\nTHE POINTER, WALKED OVER WHAT HAS NO NAME, ON A REAL SCREEN');
    // One more of those windows, where none has stood: this one's pictures and colours have no name Windows could be
    // asked for - and each has a label of Windows' own that comes up under a pointer at rest, in the print such a label
    // has on a real Windows. The pointer is the real one: HUELLA's hands move it, and Wine puts the label up.
    const at = () => { const m = X('getmouselocation').toString().match(/x:(\d+) y:(\d+)/); return m ? [+m[1], +m[2]] : []; };
    const eq2 = (a, b) => a.length === 2 && a[0] === b[0] && a[1] === b[1];
    const ink = { 'Black ink': [675, 654], 'Red ink': [715, 654], 'Lavender ink': [755, 654], 'Gold ink': [795, 654] };
    // (The other program's hook on the mouse has to come off for this: under Wine, with such a hook on, a program's own
    // move of the pointer never reaches the screen, and no label comes up under a pointer that is not there. In its
    // place the window of buttons keeps a list of its own: every press one of its buttons gets, whoever made it. It is
    // those buttons the pointer is rested on. That no key is pressed and no wheel turned, anywhere, is the stand-in's
    // to show: it sees everything the hands do.)
    try { execFileSync('wine', ['taskkill', '/f', '/im', 'witness.exe'], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); } catch (e) {}
    try { L.fs.unlinkSync(WT + '/pressed.log'); } catch (e) {}
    const pressed = () => { try { return L.fs.readFileSync(WT + '/pressed.log', 'utf8').split('\n').map((l) => l.trim()).filter((l) => l); } catch (e) { return []; } };
    spawn('wine', ['palette.exe', 'mute', 'at=640,555', 'log=pressed.log'], { cwd: WT, env, detached: true, stdio: 'ignore' }).unref();
    await sleep(4000);
    X('mousemove', 1200, 730); await sleep(400);
    await c.api('/api/overlay?on=1', null);
    s = await c.until((s) => s.overlay.on && s.overlay.live >= 20, 20000);
    o = await settled();
    line = o && o.marks.find((m) => m.live && m.type === 'text' && m.tag[2] > 0 && m.box[2] - m.box[0] > 300 && m.y > 120 && m.y < 500);
    shot('hover-0.png');
    check('Windows has no name for the squares of colour, and nothing moves the pointer: HOVER is off', !!o && !!line && Object.values(ink).every((q) => mark(q) && mark(q).name === '') && (await c.state()).overlay.hover === false && eq2(at(), [1200, 730]) && eq(pixel('hover-0.png', line.x, line.box[1] - 2), RED),
      o && [Object.values(ink).map((q) => mark(q) && mark(q).name), at(), (await c.state()).overlay.hover, line && [line.text, pixel('hover-0.png', line.x, line.box[1] - 2)], o.marks.filter((m) => m.y > 600 && m.x < 600).length]);
    await c.api('/api/overlay?hover=1', null);
    s = await c.until((s) => s.overlay.walk === 'go' && s.overlay.walkAt >= 1, 20000, 40);
    shot('hover-1.png');
    const away = at();
    check('switched on, with nobody at the mouse: the real pointer goes round the things that have no name, and for the round the marks are off the real screen', !!s && !eq2(away, [1200, 730]) && !eq(pixel('hover-1.png', line.x, line.box[1] - 2), RED), [away, s && s.overlay.walkOf]);
    let tip = false;
    for (const end = Date.now() + 120000; Date.now() < end; await sleep(150)) {
      s = await c.state();
      if (!tip && s.overlay.walk === 'go' && Object.values(ink).some((q) => eq2(at(), q))) { await sleep(520); shot('hover-2.png'); shot('hover-2b.png'); tip = true; }   // the label is up for a moment only: the pointer goes on once it is read
      if (s.overlay.walk === 'spent') break;
    }
    o = await settled();
    check('what came up under the resting pointer is each thing’s name: Windows’ own label, read off the real screen', s.overlay.walk === 'spent' && !!o && Object.keys(ink).every((k) => mark(ink[k]) && mark(ink[k]).name === k), o && Object.keys(ink).map((k) => mark(ink[k]) && mark(ink[k]).name));
    check('only the pointer moved: not one of the buttons it rested on was pressed', pressed().length === 0, pressed());
    check('and the pointer is back where it was found', eq2(at(), [1200, 730]), at());
    await c.api('/api/overlay?legend=1', null);
    s = await c.until((s) => s.overlay.legend === 1 && s.overlay.table === 'up', 15000);
    o = await settled();
    shot('hover-3.png');
    check('the legend lists them, each with the number that clicks it', !!s && !!o && !!o.key && Object.keys(ink).every((k) => o.key.rows.some((r) => r.name === k && Math.abs(r.x - ink[k][0]) <= 3 && Math.abs(r.y - ink[k][1]) <= 3)), o && o.key && o.key.rows.map((r) => r.name));
    await c.api('/api/overlay?legend=0', null);
    await sleep(600);
    X('mousedown', 1);                                                              // a hand presses a button of the real mouse, on the empty desk, and holds it there: nothing moves
    spawn('wine', ['palette.exe', 'mute', 'at=300,625', 'log=pressed.log'], { cwd: WT, env, detached: true, stdio: 'ignore' }).unref();   // more of them, to go round again
    let went = false;
    for (const end = Date.now() + 10000; Date.now() < end; await sleep(80)) if ((await c.state()).overlay.walk === 'go') went = true;
    const stayed = at();
    X('mouseup', 1);
    const up0 = Date.now();
    s = await c.until((s) => s.overlay.walk === 'go', 15000, 40);
    const began = Date.now() - up0;
    check('a button of the real mouse held down, the mouse at rest: the pointer is let be for as long as it is held, and goes round once it has been let go a while', !went && eq2(stayed, [1200, 730]) && !!s && began >= 2300 && began < 9000, [went, stayed, began]);
    s = await c.until((s) => s.overlay.walk === 'go' && s.overlay.walkAt >= 1, 40000, 40);
    X('mousemove', 900, 400);                                                       // a hand takes the mouse - and moves it as a hand does: for a moment, not in one leap
    for (let i = 1; i <= 6; i++) { await sleep(50); X('mousemove', 900 + 5 * i, 400 + 2 * i); }
    const stopped = await c.until((s) => s.overlay.walk === 'hand', 2000, 30);
    await sleep(1500);
    check('a hand that takes the real mouse stops it there and then, and keeps the mouse', !!s && !!stopped && eq2(at(), [930, 412]) && (await c.state()).overlay.walk === 'hand', [at(), (await c.state()).overlay.walk]);
    check('through it all the reader read none of the overlay', await pg.evaluate(() => window.__own) === 0 && (await c.state()).overlay.quit === '', [await pg.evaluate(() => window.__own), (await c.state()).overlay.quit]);
    // A picture of the real screen on the real screen: a third program shows the part with both windows of buttons
    // again, at half its size and as it is at that moment - marks and all - the way a recording program's preview does.
    // Nothing comes up over it. The things in it look like the buttons they are pictures of, and are none.
    X('mousemove', 1200, 730); await sleep(300);                                    // the hand puts the mouse back where it was, and lets go
    spawn('wine', ['mirror.exe', 'from=296,551,728,218', 'at=880,120'], { cwd: WT, env, detached: true, stdio: 'ignore' }).unref();
    const glass = [880, 120, 880 + 364, 120 + 109], rests = [];
    let spentSince = 0;
    for (const end = Date.now() + 240000; Date.now() < end; await sleep(100)) {
      const q = at();                                                               // where the real pointer is: every place inside the picture it is found at, once
      if (q.length === 2 && q[0] >= glass[0] && q[0] <= glass[2] && q[1] >= glass[1] && q[1] <= glass[3] && !rests.some((r) => Math.abs(r[0] - q[0]) <= 6 && Math.abs(r[1] - q[1]) <= 6)) rests.push(q);
      s = await c.state();
      if (s.overlay.walk !== 'spent') spentSince = 0;
      else if (!spentSince) spentSince = Date.now();
      else if (Date.now() - spentSince > 8000) break;                               // nothing left to try, and it stays so: no round is begun for what is in the picture
    }
    shot('hover-4.png');
    check('a picture of a part of the real screen, on the real screen: what stands in it is told from the things it shows. Four at the most are rested on, the rest are left alone, and there it ends', s.overlay.walk === 'spent' && rests.length >= 1 && rests.length <= 5
      && s.overlay.pics >= 8 && s.overlay.quit === '' && eq2(at(), [1200, 730]), [s.overlay.walk, rests, s.overlay.pics, s.overlay.quit, at()]);
    await c.api('/api/overlay?hover=0', null);
    await c.api('/api/overlay?on=0', null);
    s = await c.until((s) => s.overlay.on === false && s.camera === 'off', 5000);
    try { execFileSync('wine', ['taskkill', '/f', '/im', 'mirror.exe'], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); } catch (e) {}
    const untouched = pressed();
    X('mousemove', ink['Gold ink'][0], ink['Gold ink'][1]); await sleep(400); X('click', 1); await sleep(900);   // and now a hand's own click on one of them: that is on the list
    check('and no button of either window was pressed from first to last - which a press would have shown: a hand’s own click on one is on the list', untouched.length === 0 && pressed().join(' ') === 'Gold', [untouched, pressed()]);

    console.log('\nTHE FOUR MOVES, ON A REAL SCREEN');
    // The window of buttons with labels of Windows' own is still up - and beside it a second one, the same. SCOPE is
    // asked for with the real pointer in the first, and on one of its tools: that tool's label comes up under it, and
    // lies against the row of inks below. The real exe is to put the pointer aside before it reads, and to put it
    // back only when the legend is made: so the legend has that window's inks, by the names their labels gave them,
    // and nothing of the second window. A routine is locked with real clicks on two of them; a list written from the
    // legend is put on the real clipboard, taken in with 3 and sent with 4: the buttons say what was pressed, in what
    // order, and Notepad what was typed. Last, a SCOPE begun and stopped at once with a function key leaves that
    // legend as it was.
    const clipSet = (text) => { L.fs.writeFileSync(WT + '/clip.txt', text); execFileSync('wine', ['clip.exe', 'clip.txt'], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); };
    const leg = (s, name) => s.kit.legend.find((e) => e.name === name);
    const hit = (e, q) => !!e && Math.abs(e.x - q[0]) <= 3 && Math.abs(e.y - q[1]) <= 3;
    L.fs.writeFileSync(WT + '/pressed.log', '');
    await sleep(2800);                                                              // the bar that said how the last run ended is gone
    await cornerX(); await haloUp();
    X('mousemove', 735, 600); await sleep(400);                                     // in the first window of buttons, on its fill tool
    X('key', '1');
    s = await c.until((s) => s.kit.scope.on, 4000);
    check('1 on the real keyboard: SCOPE is on, over the window the real pointer is in - and nothing of the overlay is on the real screen', !!s && s.halo.up === false && s.overlay.dark === true && s.kit.scope.win[2] > 100 && s.kit.scope.win[2] < 700, s && s.kit.scope);
    let dark = true, asideK = 0;
    const t1 = Date.now(), said1 = [];
    for (const end = Date.now() + 150000; Date.now() < end; await sleep(200)) {
      s = await c.state();
      if (!s.kit.scope.on) break;
      const ov = await c.api('/api/overlay');
      dark = dark && s.overlay.dark === true && !!ov.body && ov.body.shut === true;
      if (s.halo.aside || s.halo.ring[2] > 0 || s.halo.plate[2] > 0) asideK++;
      if (s.kit.scope.says !== said1[said1.length - 1]) said1.push(s.kit.scope.says);
    }
    const ms1 = Date.now() - t1;
    check('it ends of itself, and says so', !s.kit.scope.on && /^SCOPE DONE: \d+ NAMED$/.test(s.kit.scope.msg) && dark && s.overlay.on === false, [s.kit.scope.msg, dark, s.overlay.on]);
    const nth1 = said1.map((t) => /^SCOPE (\d+) OF (\d+)/.exec(t)).filter(Boolean).map((m) => [+m[1], +m[2]]);
    // (Most of the names were learnt when HOVER went round this window, further up: there is little left to go round.)
    check('all the while it said where it was: reading the screen, looking the window over, the thing it was on of how many - and nothing in red', said1[0] === 'SCOPE: READING THE SCREEN' && nth1.length >= 1 && nth1.every((q) => q[0] >= 1 && q[0] <= q[1]) && said1.every((t) => /^SCOPE(: (READING THE SCREEN|LOOKING OVER THE WINDOW|LOOKING AGAIN|LAST LOOK|NOTHING TO GO ROUND)| \d+ OF \d+)(, \d+ NAMED)?$/.test(t)), said1);
    check('with nothing of the halo by the pointer while it read: here the camera cannot be kept from it', asideK === 0, asideK);
    // The plate that says how a SCOPE ended, as the X server's picture of the screen has it: the colour of its
    // ground, where the real exe says it stands. It goes where the pointer goes, and the pointer is being put back
    // about now: so it is looked at when it has stood still across the taking of the picture.
    const plateShot = async (name, msg) => {
      for (let i = 0; i < 6; i++) {
        if (!(await c.until((h) => h.halo.aside === true && h.halo.plate[2] > 0 && h.halo.hub === msg, 3000))) return [];
        await sleep(300);
        const was = await c.state();
        shot(name);
        const is = await c.state();
        if (was.halo.plate[2] > 0 && was.halo.hub === msg && is.halo.hub === msg && was.halo.plate.join() === is.halo.plate.join()) return pixel(name, was.halo.plate[0] + 3, was.halo.plate[1] + 3);
      }
      return [];
    };
    const GREEN = [0x1F, 0x7A, 0x33], pe = await plateShot('scope-end.png', s.kit.scope.msg);
    check('and when it is done, that is said on the real screen, by the pointer, in green', eq(pe, GREEN), [(await c.state()).halo.plate, pe]);
    console.log('        (that SCOPE took ' + (ms1 / 1000).toFixed(1) + ' s: ' + said1.join(' / ') + ')');
    check('and the real pointer is back on the tool it was found on', eq2(at(), [735, 600]), at());
    check('the legend has that window\'s inks, by the names their labels gave them, each with the point that clicks it', Object.keys(ink).every((k) => hit(leg(s, k.toUpperCase().replace(' ', '_')), ink[k])), s.kit.legend.map((e) => e.name + ' ' + e.x + ',' + e.y));
    const winK = s.kit.scope.win;
    check('and nothing outside that window: not the second window of buttons, not Notepad', s.kit.legend.length >= 4 && s.kit.legend.every((e) => e.x >= winK[0] && e.x < winK[0] + winK[2] && e.y >= winK[1] && e.y < winK[1] + winK[3]), [winK, s.kit.legend.filter((e) => e.x < winK[0] || e.x >= winK[0] + winK[2])]);
    check('not one button was pressed for it', pressed().length === 0, pressed());
    await cornerX(); await haloUp();
    X('key', '2');
    s = await c.until((s) => s.mode === 'rec', 4000);
    X('mousemove', ink['Gold ink'][0] + 3, ink['Gold ink'][1] - 2); await sleep(350); X('click', 1); await sleep(500);
    X('mousemove', ink['Red ink'][0], ink['Red ink'][1]); await sleep(350); X('click', 1); await sleep(700);
    X('key', 'F5');
    s = await c.until((s) => s.mode === 'idle' && s.halo.up && s.halo.menu === 'name', 5000);
    check('a routine locked with two real clicks, and ended with a function key: the halo comes up to ask what it is called', !!s, (await c.state()).halo);
    const linesK = probe().lines;
    X('type', '--delay', '60', 'two inks'); await sleep(300);
    s = await c.state();
    check('the real keyboard types its name on the halo', s.halo.text === 'two inks', s.halo.text);
    X('key', 'Return');
    s = await c.until((s) => s.halo.menu === '' && s.kit.routines.length === 1 && s.kit.routines[0].name === 'two inks', 4000);
    check('Enter: the routine has its name, and its clicks are clicks on things of the legend', !!s && s.kit.routines[0].lines.join() === 'CLICK GOLD_INK,CLICK RED_INK' && pressed().join(' ') === 'Gold Red', s ? s.kit.routines[0] : (await c.state()).kit.routines);
    check('none of that typing reached Notepad', probe().lines === linesK, [linesK, probe().lines]);
    X('key', 'Escape'); await haloGone();
    L.fs.writeFileSync(WT + '/pressed.log', '');
    X('mousemove', 500, 300); await sleep(200); X('click', 1); await sleep(400);   // Notepad has the keyboard
    clipSet('Here it is:\n```\nROUTINE "three inks and a line"\nCLICK LAVENDER_INK\nCLICK BLACK_INK\nWAIT 150\nCLICK GOLD_INK\nCLICK 500,300\nKEY CTRL+END\nTYPE "sent by a list"\nKEY ENTER\nEND\n```\n');
    await cornerX(); await haloUp();
    X('key', '3');
    s = await c.until((s) => s.kit.lists.length === 1 && /^LOADED/.test(s.halo.hub), 5000);   // the halo says so a moment after it is so: its plate is drawn afresh no more than thirty times a second
    check('3 on the real keyboard: the list on the real clipboard is taken in, and the halo says so', !!s && s.kit.lists[0].name === 'three inks and a line' && s.kit.lists[0].n === 8, s ? s.kit.lists : [(await c.state()).kit.load, (await c.state()).halo.hub]);
    X('key', '4');
    s = await c.until((s) => s.halo.menu === 'send' && s.halo.keys.length === 2, 4000);
    X('key', '1');
    s = await c.until((s) => s.mode === 'idle' && s.last.state === 'done', 15000);
    await sleep(700);
    check('4, and its figure: the list is sent, and the buttons say what was pressed, in the order the list has it', !!s && /^SENT "three inks and a line": 8 COMMANDS IN /.test(s.last.msg) && pressed().join(' ') === 'Lavender Black Gold', [s && s.last, pressed()]);
    const endK = probe();
    check('what it types is typed into Notepad, and its Enter is a line more there', endK.lines === linesK + 1, [linesK, endK.lines]);
    check('at the end of the text: Ctrl was still down when End went down, with the pointer only just come into Notepad from another window', endK.first > 200, endK);
    check('with nothing read for it: the camera off from first to last', s.camera === 'off' && s.refused === 0, s && [s.camera, s.refused]);
    clipSet('KEY BACKSPACE x15\n');                                                    // fourteen letters and the Enter
    await cornerX(); await haloUp();
    X('key', '3');
    await c.until((s) => s.kit.lists.length === 2, 5000);
    X('key', '4'); await c.until((s) => s.halo.menu === 'send', 4000);
    X('key', '1');
    s = await c.until((s) => s.mode === 'idle' && s.last.state === 'done' && /BACKSPACE|LIST/.test(s.last.msg), 15000);
    await sleep(500);
    check('and a second list, one key fifteen times, takes it out again', !!s && probe().lines === linesK, [s && s.last, linesK, probe().lines]);
    const legK = (await c.state()).kit.legend.map((e) => e.name + ' ' + e.x + ',' + e.y).join(' | ');
    await sleep(2600);
    await cornerX(); await haloUp();
    X('mousemove', 735, 600); await sleep(300);
    X('key', '1');
    s = await c.until((s) => s.kit.scope.on, 4000);
    const rowK = !!s && !!(await c.until((s) => s.row.on, 2000));
    X('key', 'F5');
    s = await c.until((s) => !s.kit.scope.on, 4000);
    await sleep(400);
    const sK = await c.state();
    check('SCOPE begun again and stopped at once with a function key - the row is the real exe\'s own while SCOPE is on: it says it was stopped too soon, and the legend is as it was', rowK && !!s && s.kit.scope.msg === 'SCOPE STOPPED TOO SOON: THE LEGEND IS AS IT WAS' && sK.kit.legend.map((e) => e.name + ' ' + e.x + ',' + e.y).join(' | ') === legK && sK.overlay.on === false && sK.row.on === false && sK.mode === 'idle', [rowK, s && s.kit.scope.msg, sK.row, sK.kit.legend.length]);
    // r29. SCOPE left to finish, three times more.
    const scopeAt = async (px, py) => {
      await sleep(2600);
      await cornerX(); await haloUp();
      X('mousemove', px, py); await sleep(300);
      const t0 = Date.now(), said = [];
      X('key', '1');
      let x = await c.until((s) => s.kit.scope.on, 4000);
      const went = !!x;
      for (const end = Date.now() + 150000; x && Date.now() < end; await sleep(150)) {
        x = await c.state();
        if (!x.kit.scope.on) break;
        if (x.kit.scope.says !== said[said.length - 1]) said.push(x.kit.scope.says);
      }
      const ms = Date.now() - t0;
      const px1 = x ? await plateShot('scope-again.png', x.kit.scope.msg) : [];
      console.log('        (that SCOPE took ' + (ms / 1000).toFixed(1) + ' s: ' + said.join(' / ') + ')');
      return { went, s: x, said, ms, plate: px1 };
    };
    // the same things by the same names, each within a few dots of where it was: one reading of a screen is not to the dot the next
    const sameLeg = (a, b) => a.length === b.length && b.every((e) => a.some((o) => o.name === e.name && o.kind === e.kind && Math.abs(o.x - e.x) <= 4 && Math.abs(o.y - e.y) <= 4));
    const legShow = (x) => x.kit.legend.map((e) => e.name + ' ' + e.x + ',' + e.y).join(' | ');
    const HALO_RED = [0xB3, 0x26, 0x1E];
    // First where there is nothing to name. The list's click in Notepad has put Notepad in front of the window of
    // buttons - all of that window but its lowest strip is behind it now - and a caret blinks at the end of
    // Notepad's text. Asked for where the buttons were, SCOPE finds lines of Notepad's print and nothing it could
    // call by a name: it is to say so in red, soon, and to leave the legend it made of the buttons as it was. (Up to
    // r28 this was a SCOPE that waited seven seconds for the caret to stand still, moved nothing, called itself
    // done, and left an empty legend.)
    L.fs.writeFileSync(WT + '/pressed.log', '');
    shot('scope-behind.png');
    let rN = await scopeAt(735, 600);
    check('SCOPE where there is nothing to name - Notepad has been put in front of the buttons: it says so on the real screen, in red, and the legend is as it was', rN.went && !!rN.s && rN.s.kit.scope.msg === 'SCOPE FOUND NOTHING TO NAME HERE: THE LEGEND IS AS IT WAS' && legShow(rN.s) === legK && eq(rN.plate, HALO_RED) && rN.s.overlay.on === false, [rN.s && rN.s.kit.scope.msg, rN.s && legShow(rN.s), rN.plate]);
    check('and soon: it does not wait for a screen with a blinking caret on it to stand still', rN.ms < 6500 && rN.said.every((t) => !/WAITS|NO READING/.test(t)), [rN.ms, rN.said]);
    // Then the window of buttons in front again: a new one, where the first stood. Every name is known, so there is
    // nothing new - and the caret blinks on, beside it.
    try { execFileSync('wine', ['taskkill', '/f', '/im', 'palette.exe'], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); } catch (e) {}
    await sleep(1500);
    spawn('wine', ['palette.exe', 'mute', 'at=640,555', 'log=pressed.log'], { cwd: WT, env, detached: true, stdio: 'ignore' }).unref();
    await sleep(4000);
    L.fs.writeFileSync(WT + '/pressed.log', '');
    shot('scope-front.png');
    rN = await scopeAt(735, 600);
    check('SCOPE over the buttons once more, every name known: it says there is nothing new - so many named, as before - and the legend is as it was', rN.went && !!rN.s && rN.s.kit.scope.msg === 'SCOPE: NOTHING NEW - ' + sK.kit.legend.length + ' NAMED, AS BEFORE' && sameLeg(sK.kit.legend, rN.s.kit.legend) && rN.s.overlay.on === false, [rN.s && rN.s.kit.scope.msg, rN.s && legShow(rN.s), legK, rN.ms]);
    await sleep(300);
    check('with the real pointer back where it was found, and not one button pressed', eq2(at(), [735, 600]) && pressed().length === 0, [at(), pressed()]);
    // CLEAR ALL, on the page: the real exe's slate is wiped, and the file it is kept in.
    s = await c.state();
    const fullW = [s.kit.legend.length, s.kit.routines.length, s.kit.lists.length];
    await pg.locator('#huKitClear').click();
    await sleep(400);
    const armedW = (await pg.locator('#huKitClear').innerText()).replace(/\s+/g, ' ').trim();
    await pg.locator('#huKitClear').click();
    s = await c.until((x) => x.kit.legend.length === 0 && x.kit.routines.length === 0 && x.kit.lists.length === 0, 4000);
    await sleep(500);
    let keptW = {};
    try { keptW = JSON.parse(L.fs.readFileSync(WT + '/huella-kit.json', 'utf8')); } catch (e) { keptW = { legend: [String(e)] }; }
    check('CLEAR ALL on the page, tapped twice: the real exe has no legend, no routine and no list left - nor has the file it keeps them in', fullW[0] >= 4 && fullW[1] === 1 && fullW[2] === 2 && /^TAP AGAIN TO CLEAR/.test(armedW) && !!s && (keptW.legend || []).length === 0 && (keptW.routines || []).length === 0 && (keptW.lists || []).length === 0, [fullW, armedW, !!s, keptW.legend, keptW.routines, keptW.lists]);
    // And after that SCOPE has every thing to go round again - with the caret blinking beside it all the while.
    rN = await scopeAt(735, 600);
    const nthN = rN.said.map((t) => /^SCOPE (\d+) OF (\d+)/.exec(t)).filter(Boolean).map((m) => [+m[1], +m[2]]);
    check('SCOPE after that goes round every thing afresh - the names it had learnt went with the rest - saying which it is on, of how many, and how many it has named', rN.went && nthN.length >= 4 && nthN[0][0] === 1 && nthN[nthN.length - 1][0] === nthN[nthN.length - 1][1] && rN.said.some((t) => /, \d+ NAMED$/.test(t)) && rN.said.every((t) => !/WAITS|NO READING/.test(t)) && pressed().length === 0, [rN.said, pressed()]);
    check('and it makes the same legend anew, and says in green that it is done', !!rN.s && rN.s.kit.scope.msg === 'SCOPE DONE: ' + sK.kit.legend.length + ' NAMED' && sameLeg(sK.kit.legend, rN.s.kit.legend) && eq(rN.plate, GREEN), [rN.s && rN.s.kit.scope.msg, rN.s && legShow(rN.s), rN.plate]);
    try { execFileSync('wine', ['taskkill', '/f', '/im', 'palette.exe'], { cwd: WT, env, timeout: 30000, stdio: 'ignore' }); } catch (e) {}
    await sleep(1200);
    probe('top');

    check('the page raised no error of its own', pageErrors.length === 0, pageErrors);
    console.log('\n' + (await pg.locator('#huSteps').innerText()).split('\n').filter((l) => l.trim()).join('\n'));
  } finally {
    if (ctx) await ctx.close();
    await br.close();
  }
  const t = L.tally();
  console.log(`\n${t.pass} passed, ${t.fail} failed` + (t.fail ? ':\n  ' + t.fails.join('\n  ') : ''));
  process.exit(t.fail ? 1 : 0);
})().catch((e) => { console.error(e); process.exit(2); });
