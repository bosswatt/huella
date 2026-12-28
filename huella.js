/* HUELLA r21 - the page's side of a macro recorder that keeps WHAT each click landed on as well as WHERE.

   The program (huella-r21.exe) is the camera, the ears and the hands. This script is added to CADENA LINCE r3 as the
   program serves it - the LINCE file itself is not touched - and it is the reader:

     the loop   one request is always open to the program. Whenever the screen has changed, the new frame comes back,
                LINCE reads it, and the next is asked for the moment that reading is done. Nothing waits on a timer,
                so it keeps eating with the window covered or the tab in the background.
     a click    the program names the frame taken just BEFORE the click. If that frame was already read, the answer
                is there at once; if not, the frame comes along and is read now. One question is answered:
                was that a zone I recognise? The answer is kept with the click as its WHAT; x,y stay as its WHERE.
                A click is made with the left button, the right, or the wheel pressed down: all three are kept, and
                all three are made again on a run.
     the wheel  a turn of the wheel is a step too: where the cursor stood, and - the same question as for a click -
                what stood under it. The program adds what the wheel cannot say: how far the page went for it, in
                pixels, measured off the camera's frames. On a run the hands turn the wheel over the same point until
                the page has gone as far again - further than the recording's notches, or back, if that is what it
                takes - and say what came of it. A turn is not aimed at a thing: what stood under the cursor is for
                the reader, and is not looked for again. It waits for the screen to come to rest - and, where it
                follows a click or typing, for as long as it waited in the recording - and it never holds a run.
     a run      for each click the same question is asked the other way round: where does that zone stand on the screen
                as it is now? When it is found, and found in the same place twice (or the screen has stopped changing),
                the program is told to click there. A step that landed on nothing recognised goes back to its WHERE.
     typing     what is typed between two clicks is one step, kept by the program key by key. It is not aimed: on a run
                the program's hands play it back, on the rhythm it was typed, into whatever window has the keyboard.
     starting   RECORD and PLAY are pressed on this page, and each begins at once. Until r29 each had a wait set
                under it, to put the right window in front in; the halo is asked on in the window that is meant, and
                the waits are gone. While a recording or a run is on, F1 to F11 are the program's own keys and any
                one of them ends it. Nothing else on the mouse or the keyboard is the program's own.
     clicks     every click is a click of its own: two in quick succession are two steps, and are played as two.
     selecting  a left press that travels before it lets go is a selection, not a click. It is answered twice: what
                stood where it began, as for any click, and - once it has let go - what stood where it ended and what
                print lies between the two, read off the frame from before the press. On a run the hands make the
                selection again: down where it began, across, up where it ended.
     notes      once a recording is done, every step has a field for a note: what the step is, why it is done. Nothing
                asks for one while a recording is on.
     the bar    while a run is on the program keeps a bar of its own on the screen. This script tells it where the run
                is - the step, and how it reads - each time that changes. Where the camera cannot be kept from seeing
                the bar, nothing read where the bar stands is taken for part of the screen. RESTART on the bar ends the
                run in hand and asks for a new one: this script finds a run it has not begun, and begins it.
     holding    a click that does not show up in time does not end the run: the run is held there and the user is asked,
                on the bar and here. LOOK AGAIN looks for the step once more; NEXT STEP goes on with the one after it.
                The user's own next click with that step's button answers as well: the program hears it and says
                the step is done, and the run goes on with the one after it.
     overlay    OVERLAY, on this page and nowhere else, has the program draw the reading on the screen itself: a box
                round every zone, and the x,y of its middle beside it. While it is on and nothing else is, the camera
                looks, this script reads every frame as it does for a recording, and hands each reading - the zones, and
                the frame they were read from - to the program. Which marks stand, where their numbers go and how the
                camera is kept from reading them back is all the program's business (overlay.go). So are the names
                the program asks Windows for (names.go) and the legend that lists them (legend.go). This script only
                says how large the print is to be, whether names and a legend are wanted, and shows what the program
                says it has put up. With HOVER on, the program walks the pointer over what has no name (hover.go);
                for that, this script looks again, and more closely, at whatever has changed on the screen since a
                round of that began, and hands over the print it finds there - and while a round is on it reads
                nothing else: no picture is read whole until the round is over.
     the halo   the program's own controls, on the screen, round the pointer: asked for with the pointer in a corner
                of the screen, any of the four, and worked with the keys written on it (halo.go). While it is up and
                the camera is kept from it, the camera looks, this
                script reads every frame, and hands each reading - every zone, with its print - to the program, which
                says on the halo what stands under the pointer. This page says whether the corners are listened
                for and whether the halo is to be in pictures of the screen, and can put it up and take it down.
     the kit    the four moves the halo is for (kit.go), and what they leave: SCOPE's legend and LOCK's routines,
                in one box of print with a button that copies it; a box to paste a list of commands into, and LOAD;
                and every routine and list, each with its name, what it does, and SEND. While SCOPE is on, each
                zone goes to the program with its print as well: a thing that prints its own name has said it.

   Every x,y is a real pixel of the primary screen: frame = capture. */
(function () {
  'use strict';
  var HU = window.HUELLA || {}, LINCE = window.LINCE;
  if (!LINCE || !HU.token) return;

  var CLIENT = Date.now().toString(36) + Math.random().toString(36).slice(2, 8);
  var CAP = { frame: 'capture' };
  var WAIT_MS = 8000;        /* how long a step waits for its target to show up before the run is held there and the user asked */
  var AGAIN_MS = 4000;       /* and how long it is looked for when the user says: look again */
  var STILL_MS = 2500;       /* how long a turn of the wheel waits for the screen to come to rest before it turns all the same */
  var NEAR = 0.06;           /* a click on nothing is tied to print standing within this much of the screen's height */
  var GAP = [350, 1500];     /* the pause after a click, taken from the recording but kept between these (ms) */
  /* A turn of the wheel that follows a click or typing has nothing to look for: the pause it had in the recording is
     all there is to say how long the page took to be there. So that pause is kept whole, up to as long as a click waits. */
  var SEL_MAX = 4000;        /* the print a selection took in is kept no longer than this */
  var COL = LINCE.colors;

  var st = { mode: 'idle', seq: -1, steps: [], screen: [0, 0], play: { tok: 0, delay: 0 }, bar: {}, last: {}, file: '', overlay: {}, halo: {}, kit: {} };
  var cache = [];            /* the last three frames read: { id, res } */
  var lastId = 0, view = null, painted = null, off = null;
  var mark = null, markN = 0; /* the last click answered or made, for the picture */
  var run = null;            /* the run in hand */
  var ran = { tok: -1, did: {}, fail: -1, msg: '' };
  var stats = { n: 0, q: 0, ms: 0, zones: 0, times: [] };
  var gone = false, note = '', ask = '';   /* ask: what a run is waiting on the user for */
  var pageAgain = false;                   /* LOOK AGAIN was pressed on this page, not on the bar */
  try { localStorage.removeItem('huella-wait'); } catch (e) {}      /* the waits a browser kept for RECORD and PLAY until r29: there are none now, and none is handed to the program */
  var hud = { sent: '', said: null, past: [], base: null };      /* the overlay: the reading the program was last handed, and what it made of it; and, for HOVER, the last few readings handed over and the one a round began with */
  var lensSent = 0;                        /* the halo: the newest reading the program has been handed for it */
  var keptOver = null, overSet = 0;        /* how this browser last had the overlay - how large its numbers, which kind of window - and when that was last set here */
  try { keptOver = JSON.parse(localStorage.getItem('huella-overlay-2') || 'null'); } catch (e) { keptOver = null; }

  var $ = function (id) { return document.getElementById(id); };
  function el(tag, cls, txt) { var e = document.createElement(tag); if (cls) e.className = cls; if (txt != null) e.textContent = txt; return e; }
  function clamp(v, lo, hi) { return v < lo ? lo : v > hi ? hi : v; }
  function api(path, body) {
    var o = { headers: { 'X-Huella': HU.token }, cache: 'no-store' };
    if (body !== undefined) { o.method = 'POST'; o.body = JSON.stringify(body); }
    return fetch(path, o);
  }

  /* ------------------------------------------------------------ reading ------------------------------------------------------------ */

  /* the camera hands over GDI's own bytes (blue first); LINCE wants red first. Swapped in place, alpha made solid. */
  function read(buf, W, H, id) {
    var p = new Uint32Array(buf, 0, W * H);
    for (var i = 0; i < p.length; i++) { var v = p[i]; p[i] = 0xFF000000 | (v & 0xFF00) | ((v & 0xFF) << 16) | ((v >>> 16) & 0xFF); }
    var t0 = performance.now();
    var res = LINCE.analyze(new Uint8Array(buf), W, H, {});
    var t1 = performance.now();
    stats.n++; stats.ms = Math.round(t1 - t0); stats.zones = res.zones.length;
    stats.times.push(t1); if (stats.times.length > 6) stats.times.shift();
    cache.push({ id: id, res: res }); if (cache.length > 3) cache.shift();
    if (id > lastId) { lastId = id; view = res; }
    return res;
  }
  /* HOVER, while a round is on: a picture is not read whole. It is kept, with the zones of the picture the round began
     with, to be held against that picture - what is no longer the same is read (closer(), below), and that is all a
     round wants of it. On a large screen the whole reading is most of the time a round takes. */
  function glance(buf, W, H, id) {
    var p = new Uint32Array(buf, 0, W * H);
    for (var i = 0; i < p.length; i++) { var v = p[i]; p[i] = 0xFF000000 | (v & 0xFF00) | ((v & 0xFF) << 16) | ((v >>> 16) & 0xFF); }
    var res = { W: W, H: H, rgba: new Uint8Array(buf), zones: hud.base.res.zones, quick: true };
    stats.q++;
    cache.push({ id: id, res: res }); if (cache.length > 3) cache.shift();
    if (id > lastId) { lastId = id; view = res; }
    return res;
  }
  /* such a picture, read whole after all: the round it was kept for is over, or somebody wants to know what is in it */
  function whole(res) {
    if (!res || !res.quick) return res;
    var t0 = performance.now(), full = LINCE.analyze(res.rgba, res.W, res.H, {}), t1 = performance.now();
    stats.n++; stats.ms = Math.round(t1 - t0); stats.zones = full.zones.length;
    stats.times.push(t1); if (stats.times.length > 6) stats.times.shift();
    for (var i = 0; i < cache.length; i++) if (cache[i].res === res) cache[i].res = full;
    if (view === res) view = full;
    return full;
  }
  function cached(id, asIs) { for (var i = 0; i < cache.length; i++) if (cache[i].id === id) return asIs ? cache[i].res : whole(cache[i].res); return null; }

  function squash(s) { return String(s).toLowerCase().replace(/[^a-z0-9]+/g, ''); }
  function lev(a, b) {
    var m = a.length, n = b.length, prev = [], cur = [], i, j, t;
    for (j = 0; j <= n; j++) prev[j] = j;
    for (i = 1; i <= m; i++) { cur[0] = i; for (j = 1; j <= n; j++) cur[j] = Math.min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + (a.charCodeAt(i - 1) === b.charCodeAt(j - 1) ? 0 : 1)); t = prev; prev = cur; cur = t; }
    return prev[n];
  }
  function mid(b) { return [(b[0] + b[2] + 1) / 2, (b[1] + b[3] + 1) / 2]; }

  /* every place this print stands on a frame, in LINCE's reading order. A zone that is exactly these words comes before
     the same words inside a longer phrase; a read that is one letter off is taken only when nothing reads true. */
  function places(res, text, whole) {
    var q = squash(text), all = LINCE.find(res, text, CAP), a = [], b = [], c = [];
    for (var i = 0; i < all.length; i++) {
      var m = all[i], s = squash(m.text);
      if (s === q) { if (squash(m.zoneText) === q) a.push(m); else b.push(m); }
      else if (q.length >= 5 && Math.abs(s.length - q.length) <= 1 && lev(s, q) <= Math.floor(q.length / 5)) c.push(m);
    }
    var exact = whole ? (a.length ? a : b) : a.concat(b), list = exact.length ? exact : c;
    list.sort(function (p, r) { return (p.id - r.id) || (p.px[0] - r.px[0]); });
    return { list: list, nearly: !exact.length && c.length > 0 };
  }

  /* a zone of print as something to find again: its words (three of them, where it is a long line), where they stand,
     and how far from their middle the click fell */
  function target(res, z, x, y, kind) {
    var ws = z.words && z.words.length ? z.words : null, text = z.text, whole = true, i;
    if (ws && ws.length > 6) {
      var k = 0, kd = Infinity;
      for (i = 0; i < ws.length; i++) { var d = Math.max(0, ws[i].x0 - x, x - ws[i].x1); if (d < kd) { kd = d; k = i; } }
      var a = clamp(k - 1, 0, ws.length - 3);
      text = ws.slice(a, a + 3).map(function (w) { return w.t; }).join(' '); whole = false;
    }
    if (!squash(text)) return null;
    var c = places(res, text, whole).list, nth = -1;
    for (i = 0; i < c.length; i++) if (c[i].id === z.id) { nth = i; break; }
    if (nth < 0) return null;
    var b = c[nth].px, m = mid(b);
    var t = { kind: kind, type: z.type, text: text, whole: whole, dx: Math.round(x - m[0]), dy: Math.round(y - m[1]), box: b, nth: nth, of: c.length };
    if (!whole) t.phrase = z.text;
    return t;
  }
  /* an icon, a swatch, a tick box: found again by what LINCE says it stands beside */
  function sameNear(res, type, near) { return res.zones.filter(function (q) { return q.type === type && q.near === near; }); }
  function pictureTarget(res, z, x, y) {
    var l = sameNear(res, z.type, z.near), b = [z.x0, z.y0, z.x1, z.y1], m = mid(b);
    return { kind: 'on', type: z.type, near: z.near, dx: Math.round(x - m[0]), dy: Math.round(y - m[1]), box: b, nth: l.indexOf(z), of: l.length };
  }

  /* the one question: what stood where this click landed? */
  function whatAt(res, x, y) {
    var zs = res.zones, on = null, oa = Infinity, i, z;
    for (i = 0; i < zs.length; i++) { z = zs[i]; if (x >= z.x0 && x <= z.x1 && y >= z.y0 && y <= z.y1 && z.w * z.h < oa) { oa = z.w * z.h; on = z; } }
    var what = null, alt = null;
    if (on && on.text) what = target(res, on, x, y, 'on');
    else if (on && on.near && on.type !== 'image') what = pictureTarget(res, on, x, y);
    /* the nearest print: all there is to go by when the click landed on nothing known, a second way to an icon otherwise */
    if (!what || !what.text) {
      var best = null, bd = Math.max(40, NEAR * res.H);
      for (i = 0; i < zs.length; i++) {
        z = zs[i]; if (z === on || !z.text || !squash(z.text)) continue;
        var dx = Math.max(0, z.x0 - x, x - z.x1), dy = Math.max(0, z.y0 - y, y - z.y1), d = Math.sqrt(dx * dx + dy * dy);
        if (d < bd) { bd = d; best = z; }
      }
      var a = best ? target(res, best, x, y, 'near') : null;
      if (!what) what = a; else alt = a;
    }
    return { what: what, alt: alt };
  }

  /* the same question the other way round: where is that thing on this frame? */
  function locate(w, res) {
    var list, nearly = false;
    if (w.text) { var c = places(res, w.text, w.whole); list = c.list.map(function (m) { return m.px; }); nearly = c.nearly; }
    else if (w.near) list = sameNear(res, w.type, w.near).map(function (q) { return [q.x0, q.y0, q.x1, q.y1]; });
    else return null;
    list = list.filter(function (q) { return !onBar(q); });
    if (!list.length) return null;
    var b = null;
    if (list.length === w.of && w.nth >= 0 && w.nth < list.length) b = list[w.nth];      /* as many as there were: the same one of them */
    else { var o = mid(w.box), bd = Infinity; list.forEach(function (p) { var m = mid(p), d = Math.abs(m[0] - o[0]) + Math.abs(m[1] - o[1]); if (d < bd) { bd = d; b = p; } }); }      /* else the one nearest to where it was */
    var m2 = mid(b);
    return { x: clamp(Math.round(m2[0] + w.dx), 0, res.W - 1), y: clamp(Math.round(m2[1] + w.dy), 0, res.H - 1), box: b, how: (nearly ? 'nearly ' : '') + w.kind };
  }
  /* a place under the program's own bar, where the camera cannot be kept from seeing the bar: what is read there is the
     bar's own print - the very words the step is looking for, likely as not - and not the screen's */
  function onBar(b) {
    var r = st.bar && st.bar.seen && st.bar.rect, m = mid(b);
    return !!r && r[2] > 0 && m[0] >= r[0] && m[0] < r[0] + r[2] && m[1] >= r[1] && m[1] < r[1] + r[3];
  }
  function aim(step, res) {
    if (!step.what && !step.alt) return { x: step.x, y: step.y, box: null, how: 'at' };
    return (step.what && locate(step.what, res)) || (step.alt && locate(step.alt, res)) || null;
  }


  /* the print between the two ends of a selection, in reading order, as it stood on a frame. LINCE hands over runs of
     words, one run to a line. A selection takes the rest of its first line, every line between, and the start of its
     last - counting only lines that share ground, left to right, with its two ends, so that a column standing beside
     the paragraph is left out. A word is in when its middle is. An end that is level with no line counts by its height
     alone. This is LINCE's reading of the screen, not the program's own idea of what it has selected. */
  function between(res, ax, ay, bx, by) {
    var runs = [], i;
    for (i = 0; i < res.zones.length; i++) {
      var z = res.zones[i]; if (!z.text || !squash(z.text)) continue;
      var r = { ws: z.words && z.words.length ? z.words : [{ t: z.text, x0: z.x0, y0: z.y0, x1: z.x1, y1: z.y1 }], x0: Infinity, y0: Infinity, x1: -Infinity, y1: -Infinity };
      r.ws.forEach(function (w) { r.x0 = Math.min(r.x0, w.x0); r.y0 = Math.min(r.y0, w.y0); r.x1 = Math.max(r.x1, w.x1); r.y1 = Math.max(r.y1, w.y1); });
      r.cy = (r.y0 + r.y1) / 2; runs.push(r);
    }
    function end(x, y) {                                    /* an end, and the line it is level with: the nearest run it is not above or below */
      var best = null, bd = Infinity;
      runs.forEach(function (r) {
        var dy = Math.max(0, r.y0 - y, y - r.y1), dx = Math.max(0, r.x0 - x, x - r.x1);
        if (dy > 0.75 * (r.y1 - r.y0 + 1)) return;
        if (dy * 4 + dx < bd) { bd = dy * 4 + dx; best = r; }
      });
      return { x: x, y0: best ? best.y0 : y, y1: best ? best.y1 : y, run: best };
    }
    var A = end(ax, ay), B = end(bx, by);
    var same = Math.min(A.y1, B.y1) - Math.max(A.y0, B.y0) + 1 >= 0.5 * Math.min(A.y1 - A.y0 + 1, B.y1 - B.y0 + 1);   /* both on one line */
    if (same ? A.x > B.x : A.y0 > B.y0) { var t = A; A = B; B = t; }                                                    /* A is the end that reads first */
    var g0 = Math.min(A.x, B.x), g1 = Math.max(A.x, B.x);
    [A.run, B.run].forEach(function (r) { if (r) { g0 = Math.min(g0, r.x0); g1 = Math.max(g1, r.x1); } });
    var out = [];
    runs.forEach(function (r) {
      if (r.x1 < g0 || r.x0 > g1) return;
      var onA = r.cy >= A.y0 && r.cy <= A.y1, onB = r.cy >= B.y0 && r.cy <= B.y1;
      if (!onA && !onB && (same || r.cy < A.y1 || r.cy > B.y0)) return;
      r.ws.forEach(function (w) {
        var c = (w.x0 + w.x1 + 1) / 2;
        if (same ? c > A.x && c < B.x : (!onA || c > A.x) && (!onB || c < B.x)) out.push({ t: w.t, x: w.x0, cy: r.cy, y0: r.y0, y1: r.y1 });
      });
    });
    out.sort(function (p, q) { return p.cy - q.cy; });
    var row = 0, top = null;                                /* words whose middles fall inside one band are one line */
    out.forEach(function (w) { if (!top || w.cy > top.y1 || w.cy < top.y0) { top = w; row++; } w.row = row; });
    out.sort(function (p, q) { return (p.row - q.row) || (p.x - q.x); });
    var s = out.map(function (w) { return w.t; }).join(' ').replace(/\s+/g, ' ').trim();
    return s.length > SEL_MAX ? s.slice(0, SEL_MAX - 1) + '…' : s;
  }
  /* where a selection lets go on this frame: where its far end's WHAT stands now, as long as that lies the same way
     from the start as it did when it was recorded; failing that, as far from the start as it was */
  function farEnd(step, p, res) {
    var vx = step.to.x - step.x, vy = step.to.y - step.y;
    var q = (step.to.what && locate(step.to.what, res)) || (step.to.alt && locate(step.to.alt, res)) || null;
    if (q && (q.x - p.x) * vx + (q.y - p.y) * vy > 0) return q;
    return { x: clamp(p.x + vx, 0, res.W - 1), y: clamp(p.y + vy, 0, res.H - 1), box: null, how: 'as far' };
  }

  /* ------------------------------------------------------------ the loop ------------------------------------------------------------ */

  async function sync() {
    var r = await api('/api/state'), s = await r.json();
    if (!s.overlay) s.overlay = {};
    if (!s.halo) s.halo = {};
    if (!s.kit) s.kit = {};
    if (Date.now() - overSet < 1500 && typeof st.overlay.size === 'number') { ['size', 'px', 'solid', 'names', 'legend', 'hover'].forEach(function (k) { s.overlay[k] = st.overlay[k]; }); }
    if (keptOver && typeof keptOver === 'object') {         /* how this browser was last left: a program that has just started takes it up */
      var ask = [];
      if (typeof keptOver.size === 'number' && keptOver.size !== s.overlay.size && keptOver.size >= s.overlay.min && keptOver.size <= s.overlay.max) { s.overlay.size = keptOver.size; s.overlay.px = (s.overlay.pxs || [])[keptOver.size]; ask.push('size=' + keptOver.size); }
      if (typeof keptOver.solid === 'boolean' && keptOver.solid !== !!s.overlay.solid) { s.overlay.solid = keptOver.solid; ask.push('solid=' + (keptOver.solid ? 1 : 0)); }
      if (typeof keptOver.names === 'boolean' && keptOver.names !== !!s.overlay.names) { s.overlay.names = keptOver.names; ask.push('names=' + (keptOver.names ? 1 : 0)); }
      if ((keptOver.legend === 0 || keptOver.legend === 1 || keptOver.legend === 2) && keptOver.legend !== s.overlay.legend) { s.overlay.legend = keptOver.legend; ask.push('legend=' + keptOver.legend); }
      if (ask.length) { overSet = Date.now(); api('/api/overlay?' + ask.join('&'), null); }
    }
    keptOver = null;
    st = s;
    if (!st.overlay.on) hud.said = null;
    if (st.mode !== 'play') { run = null; ask = ''; }
    if (st.mode === 'rec') { ran.tok = -1; ran.did = {}; ran.cls = {}; ran.fail = -1; ran.msg = ''; }
    draw();
  }

  async function answer(id, x, y, res) {
    var a = res ? whatAt(res, x, y) : { what: null, alt: null };
    mark = { x: x, y: y, box: a.what ? a.what.box : null }; markN++;
    await api('/api/what', { id: id, what: a.what, alt: a.alt });
  }

  /* a selection has let go: what stood where it let go, and what print lies between its two ends */
  async function answerDrag(id, x0, y0, x, y, res) {
    var a = res ? whatAt(res, x, y) : { what: null, alt: null };
    mark = { x: x0, y: y0, x2: x, y2: y, box: null }; markN++;
    await api('/api/what', { id: id, part: 'to', what: a.what, alt: a.alt, sel: res ? between(res, x0, y0, x, y) : '' });
  }
  async function finish(ok, msg, at) {
    var tok = run.tok, skipped = run.skipped, byHand = run.byHand;
    ran.msg = msg; ran.fail = ok ? -1 : at;
    run = null;
    await api('/api/done', { tok: tok, ok: ok, msg: msg, step: at == null ? -1 : at, skipped: skipped, byHand: byHand });
  }
  /* how a run that got to its end is summed up: the steps passed over are not counted as run; the ones the user clicked for are, and are named */
  function ended() {
    var n = st.steps.length, k = run.skipped.length, h = run.byHand.length, by = h ? ', ' + h + ' BY HAND' : '';
    var t = run.shortOf.length, sh = t ? ' — ' + t + ' TURN' + (t === 1 ? '' : 'S') + ' OF THE WHEEL DID NOT TAKE THE PAGE AS FAR AS RECORDED' : '';
    return (k ? 'RAN TO THE END: ' + (n - k) + ' OF ' + n + ' STEPS, ' + k + ' SKIPPED' + by : 'RAN ALL ' + n + ' STEPS' + by) + sh;
  }

  /* how a step reads on the bar: what the hands are about to do */
  function brief(w) { return w.text ? '"' + clip(w.text, 44) + '"' : w.type + ' ' + w.near; }
  /* which button a click is made with, and what such a click is called */
  function buttonWord(step) { return step && step.button === 'right' ? 'RIGHT' : step && step.button === 'middle' ? 'MIDDLE' : 'LEFT'; }
  function clickWord(step) { return step.button === 'right' ? 'RIGHT CLICK ' : step.button === 'middle' ? 'MIDDLE CLICK ' : 'CLICK '; }
  /* how a turn of the wheel reads: which way, and how far in notches of an ordinary wheel (120 to the notch) */
  function notches(d) { var n = Math.round(Math.abs(d) / 12) / 10; return n + (n === 1 ? ' NOTCH' : ' NOTCHES'); }
  function turn(w) {
    var p = [];
    if (w.dy) p.push((w.dy < 0 ? 'DOWN ' : 'UP ') + notches(w.dy));
    if (w.dx) p.push((w.dx < 0 ? 'LEFT ' : 'RIGHT ') + notches(w.dx));
    return p.join(' · ') || 'NOWHERE';
  }
  /* a turn that is measured: straight up or down, no modifier key held */
  function plainTurn(step) { return !!(step.wheel && step.wheel.dy && !step.wheel.dx && !(step.mods && step.mods.length)); }
  /* how far the page went for a turn, as the recording has it */
  function went(step) {
    var px = step.wheel.px;
    return typeof px === 'number' ? (px === 0 ? 'THE PAGE DID NOT MOVE' : 'THE PAGE WENT ' + px + ' PX') : plainTurn(step) ? 'HOW FAR THE PAGE WENT WAS NOT MEASURED' : '';
  }
  /* what came of a turn on a run, in words, and how it is to be shown: ok, sk (short of it), no (nothing) */
  function turned(step, t) {
    var more = t.tries ? ' · ' + t.tries + ' MORE TURN' + (t.tries === 1 ? '' : 'S') : '';
    switch (t.how) {
      case 'exact': return [(t.want === 0 ? 'WHEEL · PAGE DID NOT MOVE, AS RECORDED' : 'WHEEL · ' + t.want + ' PX AS RECORDED') + more, 'ok'];
      case 'near': return ['WHEEL · ' + t.moved + ' OF ' + t.want + ' PX' + more, 'ok'];
      case 'short': return ['WHEEL · ' + t.moved + ' OF ' + t.want + ' PX, NO FURTHER', 'sk'];
      case 'none': return ['WHEEL · PAGE DID NOT MOVE', 'no'];
      case 'about': return ['WHEEL · ABOUT ' + (Math.abs(t.want - t.moved) <= 2 ? t.want : t.moved + ' OF ' + t.want) + ' PX, PART NOT SEEN' + more, 'sk'];
      case 'unread': return ['WHEEL · NOT MEASURED', 'sk'];
      case 'free': return ['WHEEL · ' + t.moved + ' PX', 'ok'];
    }
    return ['WHEEL ' + turn(step.wheel), 'ok'];
  }
  function under(step) { return step.mods && step.mods.length ? step.mods.join(' + ').toUpperCase() + ' + ' : ''; }
  function reads(step) {
    if (step.keys) return 'TYPE ' + clip(step.typed, 60);
    var w = step.what || step.alt, at = step.x + ', ' + step.y;
    if (step.wheel) return under(step) + 'WHEEL ' + turn(step.wheel) + ' AT ' + at + (step.wheel.px > 0 ? ' · PAGE ' + step.wheel.px + ' PX' : '');
    if (step.to) return 'SELECT ' + (w ? brief(w) : at) + ' → ' + (step.to.what ? brief(step.to.what) : step.to.x + ', ' + step.to.y);
    return clickWord(step) + (w ? (w.kind === 'near' ? 'NEAR ' : 'ON ') + brief(w) : 'AT ' + at);
  }
  /* the program is told where the run is, for the bar it keeps on the screen - each time that has changed */
  async function tell() {
    var step = st.steps[run.i], said = run.i + '|' + run.hold;
    if (!step || run.said === said) return;
    run.said = said;
    await api('/api/at', { tok: run.tok, i: run.i, text: reads(step), gate: run.hold });
  }
  /* a step cannot be done: the run is held there, and the user is asked - on the bar, and here */
  async function hold(why) {
    run.hold = why; ran.fail = run.i; ask = '';
    await tell();
  }

  async function begin() {
    run = { tok: st.play.tok, i: 0, t0: 0, prev: null, prevId: -1, hold: '', again: false, long: false, said: '', skipped: [], byHand: [], shortOf: [], ansN: st.play.ans ? st.play.ans.n : 0 };
    ran = { tok: run.tok, did: {}, cls: {}, fail: -1, msg: '' };
    mark = null; markN++;
    for (var s = Math.round((st.play.delay || 0) / 1000); s > 0; s--) {
      note = 'STARTS IN ' + s + ' — PUT THE RIGHT WINDOW IN FRONT · ANY OF F1–F11 OR ESC CALLS IT OFF'; draw();
      var r = await api('/api/wait?ms=1000&tok=' + run.tok);
      if (!r.ok) { run = null; note = ''; return; }
    }
    note = '';
  }

  /* a step has been carried out, or passed over: on to the next, after the pause the recording had there */
  async function advance(how, cls) {
    var was = st.steps[run.i];
    ran.did[run.i] = how; if (cls) ran.cls[run.i] = cls;
    run.i++; run.t0 = 0; run.prev = null; run.again = false; run.long = false; ask = '';
    var next = st.steps[run.i];
    if (!next) return finish(true, ended());
    await tell();
    draw();
    var w = await api('/api/wait?ms=' + clamp(next.gap || 0, GAP[0], next.wheel && was && !was.wheel ? WAIT_MS : GAP[1]) + '&tok=' + run.tok);
    if (!w.ok) run = null;
  }

  /* one look at the screen during a run. kind 'same' means the camera saw no change while we waited. */
  async function playTick(kind) {
    if (!run || run.tok !== st.play.tok) { await begin(); if (!run) return; }
    var step = st.steps[run.i];
    if (!step) return finish(true, ended());
    if (run.hold) {                                         /* held: nothing moves until the user has answered, on the bar or here */
      var a = st.play.ans;
      if (!a || a.n <= run.ansN) return;
      run.ansN = a.n; run.hold = ''; run.t0 = 0; run.prev = null; ran.fail = -1;
      if (a.what === 'skip') { run.skipped.push(run.i); return advance('SKIPPED'); }
      if (a.what === 'done') { run.byHand.push(run.i); return advance('BY HAND'); }     /* the user clicked for it: on, as if the hands had */
      /* look again: for a shorter while than the first time - unless it was said here, on this page. Then this page is
         the window in front, and the user has to get the right one there first: that takes the time the first look had. */
      run.again = true; run.long = pageAgain; pageAgain = false;
      if (run.long && !step.keys) ask = 'LOOKING AGAIN FOR STEP ' + (run.i + 1) + ' OF ' + st.steps.length + ' — PUT THE RIGHT WINDOW IN FRONT';
    }
    await tell();
    var patience = run.again && !run.long ? AGAIN_MS : WAIT_MS;
    if (step.keys) {                                        /* typed, not aimed: the hands play it back as it was typed */
      if (!run.t0) run.t0 = performance.now();
      var k = await api('/api/keys', { id: step.id, tok: run.tok });
      if (k.status === 423) {                               /* this page has the keyboard, and the macro is not meant for it */
        ask = 'STEP ' + (run.i + 1) + ' IS TYPING — PUT THE WINDOW IT GOES INTO IN FRONT';
        if (performance.now() - run.t0 > patience) return hold('CANNOT TYPE');
        draw();
        return;
      }
      ask = '';
      if (!k.ok) { run = null; return; }
      return advance('TYPED');
    }
    if (step.wheel) {                                       /* a turn of the wheel: not aimed at a thing, and never held. It goes where the cursor stood */
      if (!run.t0) run.t0 = performance.now();
      if (kind !== 'same' && performance.now() - run.t0 < STILL_MS) return;      /* the screen is still on the move: what the step before set off has not come to rest */
      var ask2 = { x: step.x, y: step.y, dy: step.wheel.dy || 0, dx: step.wheel.dx || 0, n: step.wheel.n || 1, ms: step.wheel.ms || 0, mods: step.mods || [], tok: run.tok };
      if (typeof step.wheel.px === 'number') ask2.px = step.wheel.px;      /* how far the page went for it in the recording: the hands turn until it has gone as far again */
      var wh = await api('/api/wheel', ask2);
      if (!wh.ok) { run = null; return; }
      var came = { how: 'plain' };
      try { came = await wh.json(); } catch (e) {}
      if (came.how === 'short' || came.how === 'none') run.shortOf.push(run.i);
      mark = { x: step.x, y: step.y, box: null }; markN++;
      var word = turned(step, came);
      return advance(word[0], word[1]);
    }
    var res = view;
    if (!res) return;                                       /* the camera has not handed over a frame yet */
    if (!run.t0) run.t0 = performance.now();
    var p = aim(step, res);
    if (!p) {
      run.prev = null;
      if (performance.now() - run.t0 > patience) return hold('NOT FOUND');
      if (ask) draw();
      return;
    }
    var steady = p.how === 'at' || kind === 'same' || (run.prev && run.prevId !== lastId && Math.abs(run.prev.x - p.x) <= 2 && Math.abs(run.prev.y - p.y) <= 2);
    run.prev = p; run.prevId = lastId;
    if (!steady) return;                                    /* seen once: look again before trusting it */
    if (step.to) {                                          /* a selection: down here, across, up there */
      var e = farEnd(step, p, res);
      var d = await api('/api/drag', { x: p.x, y: p.y, x2: e.x, y2: e.y, button: step.button, count: 1, mods: step.mods || [], ms: step.to.ms, tok: run.tok });
      if (!d.ok) { run = null; return; }
      mark = { x: p.x, y: p.y, x2: e.x, y2: e.y, box: p.box }; markN++;
      return advance('SELECTED ' + p.how.toUpperCase() + ' → ' + e.how.toUpperCase());
    }
    var r = await api('/api/click', { x: p.x, y: p.y, button: step.button, count: step.button === 'right' ? step.count : 1, mods: step.mods || [], tok: run.tok });      /* only the right button has a double click */
    if (!r.ok) { run = null; return; }
    mark = { x: p.x, y: p.y, box: p.box }; markN++;
    return advance((step.button === 'middle' ? 'MIDDLE ' : step.button === 'right' ? 'RIGHT ' : '') + 'CLICKED ' + p.how.toUpperCase());
  }

  /* The overlay. While it is on and nothing else is, the program is handed every new reading: each zone's box and its
     kind, and the frame they were read from. It answers with what it has made of them. When it says not now - a run's
     bar is still up, the frame is one it no longer holds - nothing is kept as handed over, and the reading, or the one
     after it, is offered again the next time round. With each zone goes the point LINCE gives for it: that point, and no
     reckoning of this script's or the program's, is the number the overlay writes. */
  async function handOver() {
    var o = st.overlay || {};
    if (!o.hover) { hud.past = []; hud.base = null; }
    if (!o.on || st.mode !== 'idle') { hud.sent = ''; return; }
    if (!view || !lastId) return;
    var said = !!o.hover, round = said && o.walk === 'go' ? o.walkBase : 0;
    if (round && (!hud.base || hud.base.id !== round)) {    /* a round has begun: the picture it began with is kept for as long as the round lasts */
      hud.base = null;
      for (var i = 0; i < hud.past.length; i++) if (hud.past[i].id === round) hud.base = hud.past[i];
      if (!hud.base && cached(round)) hud.base = { id: round, res: cached(round) };
    }
    var key = lastId + ':' + o.size + ':' + (said ? 1 : 0) + ':' + round;
    if (hud.sent === key) return;
    hud.sent = key;
    var id = lastId, res = view;
    if (res.quick && !(round && hud.base && id > hud.base.id && hud.base.res.W === res.W && hud.base.res.H === res.H)) res = whole(res);   /* the round it was kept for is over: it is read whole after all */
    if (res.quick) {                                        /* a round is on: what is no longer as the round began with is read, and only that is handed over */
      var seen = closer(res, hud.base.res), q = await api('/api/zones', { frame: id, quick: true, base: hud.base.id, news: seen.news, flood: seen.flood });
      if (!q.ok) hud.sent = '';
      return;
    }
    var scoping = !!(st.kit && st.kit.scope && st.kit.scope.on);
    var body = { frame: id, texts: said, zones: res.zones.map(function (z) {
      var o = { b: [z.x0, z.y0, z.x1, z.y1], p: [z.x, z.y], t: z.type };
      if (z.text) o.s = 1;                                  /* there is print in it: no other zone's number is to stand on that */
      if (z.text && scoping) o.x = String(z.text).slice(0, 80);          /* SCOPE: a thing that prints its own name goes into the legend by it */
      var own = z.text && (/^(\d{1,5},\d{1,5})(?=\s|$)/.exec(z.text) || /(?:^|\s)(\d{1,5},\d{1,5})$/.exec(z.text));
      if (own) o.n = own[1];                                /* print that begins or ends as two numbers and a comma: it may be one of the overlay's own - a plate, a line of the legend - read back. The program is the judge of that */
      return o;
    }) };
    if (round && hud.base) {                                /* what has come up since the round began, looked at again more closely */
      var look = id > hud.base.id ? closer(res, hud.base.res) : { news: [], flood: false };
      body.base = hud.base.id; body.news = look.news; body.flood = look.flood;
    }
    var r = await api('/api/zones', body);
    if (!r.ok) { hud.sent = ''; return; }
    if (said && (!hud.past.length || hud.past[hud.past.length - 1].id !== id)) { hud.past.push({ id: id, res: res }); if (hud.past.length > 3) hud.past.shift(); }
    try { hud.said = await r.json(); } catch (e) {}
  }

  /* The halo. While it is up and wants the screen read, the program is handed every new reading for it: each zone's
     box, the point LINCE gives for it, its kind, and its print - or, where it has none, what LINCE says it stands
     beside. What stands under the pointer, and whether it still stands there, is the program's to say: it knows where
     the pointer is. A picture that was not read whole - a round of HOVER's is on - is not handed over. When the
     program says not now, that reading is let go: the next frame brings another. */
  async function lens() {
    var h = st.halo || {};
    if (!h.reads) { lensSent = 0; return; }
    if (!view || !lastId || view.quick || lensSent === lastId) return;
    var id = lastId, res = view;
    lensSent = id;
    await api('/api/seen', { frame: id, zones: res.zones.map(function (z) {
      var o = { b: [z.x0, z.y0, z.x1, z.y1], p: [z.x, z.y], t: z.type };
      if (z.text) o.x = String(z.text).slice(0, 240);
      else if (z.near) o.n = String(z.near).slice(0, 80);
      return o;
    }) });
  }

  /* HOVER: what has come up on the screen since a round began. The two pictures are held against each other, a square
     of sixteen pixels at a time; the squares that are not the same fall into patches - a label by the pointer, the
     thing under it lit up, a line at the foot of the window. Each patch is handed to LINCE once more by itself, at
     twice the size and smoothed: a label's print is small, and LINCE makes more of it larger. The print it finds
     there goes to the program, each line with its place on the screen. Where a great part of the screen is no longer
     the same, nothing is read: the screen has changed, and the program is told so. */
  function closer(cur, was) {
    var W = cur.W, H = cur.H, G = 16, x, y, i;
    if (!cur.rgba || !was.rgba || was.W !== W || was.H !== H || cur.rgba.byteOffset % 4 || was.rgba.byteOffset % 4) return { news: [], flood: true };
    var a = new Uint32Array(cur.rgba.buffer, cur.rgba.byteOffset, W * H), b = new Uint32Array(was.rgba.buffer, was.rgba.byteOffset, W * H);
    var gw = Math.ceil(W / G), gh = Math.ceil(H / G), hot = new Uint8Array(gw * gh), n = 0;
    for (y = 0; y < H; y++) {
      var row = y * W, gr = (y / G | 0) * gw;
      for (x = 0; x < W; x++) if (a[row + x] !== b[row + x]) { var gx = x / G | 0; if (!hot[gr + gx]) { hot[gr + gx] = 1; n++; } x = (gx + 1) * G - 1; }
    }
    if (n * 5 > gw * gh) return { news: [], flood: true };
    var patches = [], stack = [];
    for (i = 0; i < hot.length; i++) {
      if (hot[i] !== 1) continue;
      var p = { x0: gw, y0: gh, x1: 0, y1: 0 };
      hot[i] = 2; stack.push(i);
      while (stack.length) {
        var k = stack.pop(), cx = k % gw, cy = (k / gw) | 0;
        p.x0 = Math.min(p.x0, cx); p.x1 = Math.max(p.x1, cx); p.y0 = Math.min(p.y0, cy); p.y1 = Math.max(p.y1, cy);
        for (var dy = -1; dy <= 1; dy++) for (var dx = -2; dx <= 2; dx++) {      /* a gap of one square along a line does not part it: the space between two words */
          var nx = cx + dx, ny = cy + dy;
          if (nx < 0 || ny < 0 || nx >= gw || ny >= gh || hot[ny * gw + nx] !== 1) continue;
          hot[ny * gw + nx] = 2; stack.push(ny * gw + nx);
        }
      }
      patches.push(p);
    }
    patches.sort(function (p, q) { return (q.x1 - q.x0 + 1) * (q.y1 - q.y0 + 1) - (p.x1 - p.x0 + 1) * (p.y1 - p.y0 + 1); });
    var news = [], small = document.createElement('canvas'), big = document.createElement('canvas');
    for (i = 0; i < patches.length && i < 8; i++) {
      var q = patches[i], x0 = Math.max(0, q.x0 * G - 8), y0 = Math.max(0, q.y0 * G - 8), x1 = Math.min(W, (q.x1 + 1) * G + 8), y1 = Math.min(H, (q.y1 + 1) * G + 8), w = x1 - x0, h = y1 - y0;
      if (w * h > 600000) return { news: [], flood: true };         /* one patch as large as that is no label */
      var crop = new Uint8ClampedArray(w * h * 4);
      for (y = 0; y < h; y++) crop.set(cur.rgba.subarray(((y0 + y) * W + x0) * 4, ((y0 + y) * W + x0 + w) * 4), y * w * 4);
      small.width = w; small.height = h; small.getContext('2d').putImageData(new ImageData(crop, w, h), 0, 0);
      big.width = w * 2; big.height = h * 2;
      var g = big.getContext('2d', { willReadFrequently: true }); g.imageSmoothingEnabled = true; g.imageSmoothingQuality = 'high'; g.drawImage(small, 0, 0, w * 2, h * 2);
      var twice = g.getImageData(0, 0, w * 2, h * 2).data, res;
      try { res = LINCE.analyze(new Uint8Array(twice.buffer, twice.byteOffset, twice.length), w * 2, h * 2, {}); } catch (e) { continue; }
      res.zones.forEach(function (z) {
        if (z.text && news.length < 48) news.push({ b: [x0 + (z.x0 >> 1), y0 + (z.y0 >> 1), x0 + (z.x1 >> 1), y0 + (z.y1 >> 1)], w: String(z.text).slice(0, 96) });
      });
    }
    return { news: news, flood: false };
  }

  async function loop() {
    for (;;) {
      var r;
      try { r = await api('/api/next?c=' + CLIENT + '&after=' + lastId + '&seq=' + st.seq + '&wait=' + (st.mode === 'play' ? 250 : 25000)); }
      catch (e) { if (!gone) { gone = true; draw(); } await new Promise(function (ok) { setTimeout(ok, 1000); }); continue; }
      if (r.status === 403) { dead('THIS TAB BELONGS TO AN EARLIER RUN OF THE PROGRAM — CLOSE IT AND USE THE ONE THE PROGRAM JUST OPENED'); return; }
      gone = false;
      var kind = r.headers.get('X-Kind');
      if (kind === 'retired') { dead('A NEWER TAB TOOK OVER — THIS ONE HAS STOPPED'); return; }
      try {
        var res = null, id = +r.headers.get('X-Frame') || 0;
        if (+r.headers.get('X-Seq') !== st.seq) await sync();          /* first what is on: it says how a picture is to be read */
        if (kind === 'frame' || kind === 'click' || kind === 'drag') {
          var ov = st.overlay || {}, W = +r.headers.get('X-W'), H = +r.headers.get('X-H');
          var fast = kind === 'frame' && st.mode === 'idle' && !!ov.on && !!ov.hover && ov.walk === 'go' && !!hud.base && hud.base.id === ov.walkBase && id > hud.base.id;   /* a round of HOVER's is on: see glance() */
          if (r.headers.get('X-Body') === '1') { var buf = await r.arrayBuffer(); res = fast && hud.base.res.W === W && hud.base.res.H === H ? glance(buf, W, H, id) : read(buf, W, H, id); }
          else res = cached(id, fast);
        }
        if (kind === 'click') await answer(+r.headers.get('X-Step'), +r.headers.get('X-X'), +r.headers.get('X-Y'), res);
        if (kind === 'drag') await answerDrag(+r.headers.get('X-Step'), +r.headers.get('X-X0'), +r.headers.get('X-Y0'), +r.headers.get('X-X'), +r.headers.get('X-Y'), res);
        if (st.mode === 'play' && !(st.kit && st.kit.send && st.kit.send.on)) await playTick(kind);      /* a list that is sent is the program's own to run: nothing is read for it */
        await handOver();
        await lens();
      } catch (e) { console.error(e); note = 'ERROR: ' + (e && e.message || e); }
      draw();
    }
  }

  /* ------------------------------------------------------------ the panel ------------------------------------------------------------ */

  var css = document.createElement('style');
  css.textContent = [
    '#huStrip{display:flex;flex-wrap:wrap;justify-content:space-between;gap:4px 14px;font-size:12px;font-weight:700;letter-spacing:.06em;color:var(--sec);line-height:1.4;min-height:20px;margin-bottom:10px}',
    '#huStrip b{color:var(--ink)}',
    '#huView{border:1px solid var(--line);background:var(--inset);line-height:0;margin-bottom:10px}',
    '#huCv{display:block;width:100%;height:auto}',
    '#huSteps{border-top:2px solid var(--heavy);margin-bottom:10px}',
    '.hu-step{display:flex;gap:10px;align-items:baseline;padding:10px 6px;border-bottom:1px solid var(--line);border-left:6px solid transparent;min-height:56px}',
    '.hu-step.now{border-left-color:var(--ink);background:var(--inset)}',
    '.hu-n{font-weight:700;min-width:1.8em;text-align:right;font-variant-numeric:tabular-nums}',
    '.hu-b{flex:1 1 auto;min-width:0;font-size:15px;line-height:1.45;word-break:break-word}',
    '.hu-k{display:block;color:var(--sec);font-size:12px;letter-spacing:.04em;margin-top:2px}',
    '.hu-t{display:inline-block;font-size:11px;font-weight:700;letter-spacing:.08em;color:#FFFFFF;padding:2px 6px;margin-right:8px}',
    '.hu-t.on{background:var(--ok)}.hu-t.near{background:var(--amber)}.hu-t.at{background:var(--meta)}.hu-t.rd{background:var(--blue)}.hu-t.ky{background:var(--ink)}.hu-t.sl{background:var(--violet)}.hu-t.wh{background:var(--sec)}',
    '.hu-s{display:block;margin-top:6px;padding-left:8px;border-left:4px solid var(--violet);font-size:14px;line-height:1.45}',
    '.hu-step input.hu-note{display:block;width:100%;margin-top:8px}',
    '.hu-r{font-size:11px;font-weight:700;letter-spacing:.08em;white-space:nowrap}.hu-r.ok{color:var(--ok)}.hu-r.no{color:var(--err)}.hu-r.sk{color:var(--amber)}.hu-r.bh{color:var(--blue)}',
    '#huTop>button{align-self:flex-start}',
    '.hu-wait{display:flex;gap:6px;align-items:stretch}',
    '.hu-wait button{flex:0 0 56px;width:56px;padding:0;font-size:24px;font-weight:400;line-height:1}',
    '.hu-wl{flex:1 1 auto;display:flex;align-items:center;justify-content:center;min-height:56px;padding:0 8px;border:1px solid var(--line);background:var(--inset);font-size:13px;font-weight:700;letter-spacing:.06em;font-variant-numeric:tabular-nums;white-space:nowrap}',
    '#huRec[aria-pressed="true"]{background:var(--err);border-color:var(--err);color:#FFFFFF}',
    '#huOver{flex:0 0 auto;min-width:236px}#huOverRow .hu-wait{flex:0 0 auto}#huOverRow .hu-wl{min-width:176px}#huOverThru,#huOverNames,#huOverKey,#huOverHover{flex:0 0 auto;min-width:236px}#huOverRow{flex-wrap:wrap}',
    '#huHaloRow{flex-wrap:wrap}#huHalo,#huHaloUp,#huHaloShow{flex:0 0 auto;min-width:236px}',
    '#huKit{border-top:2px solid var(--heavy);margin-bottom:10px;padding-top:10px}#huKitRow,#huLoadRow{flex-wrap:wrap}#huKitRow button,#huLoadRow button{flex:0 0 auto;min-width:236px}',
    '#huKit textarea{display:block;width:100%;box-sizing:border-box;margin:0 0 10px;padding:10px;border:1px solid var(--line);background:var(--inset);color:var(--ink);font:13px/1.45 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;white-space:pre;overflow:auto;resize:vertical}',
    '#huKitText{height:240px}#huLoadText{height:120px}',
    '.hu-list{display:flex;gap:10px;align-items:center;padding:8px 6px;border-bottom:1px solid var(--line);min-height:56px;flex-wrap:wrap}',
    '.hu-list input{flex:1 1 220px;min-width:0;min-height:44px;font-size:15px}.hu-list button{flex:0 0 auto;min-width:132px;min-height:56px}',
    '.hu-list .hu-k{flex:1 1 100%;margin:0;white-space:pre-wrap;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}',
    '.hu-list details.hu-k summary{cursor:pointer;min-height:44px;display:flex;align-items:center;white-space:normal}.hu-list details.hu-k div{white-space:pre-wrap;max-height:420px;overflow:auto;padding:6px 0}',
    '.hu-t.lk{background:var(--ink)}.hu-t.ld{background:var(--ok)}',
    '#huLegacy{font-size:12px;font-weight:700;letter-spacing:.06em;color:var(--sec);border-top:2px solid var(--heavy);padding-top:10px;margin-bottom:10px}',
    '#huKitHead{font-size:12px;font-weight:700;letter-spacing:.06em;color:var(--sec);margin:0 0 8px}#huLoadErr{color:var(--err);font-size:13px;line-height:1.45;margin:0 0 10px;white-space:pre-wrap}',
    '@keyframes huPulse{50%{opacity:.25}}',
    '#huDot{display:inline-block;width:10px;height:10px;background:var(--meta);margin-right:7px}',
    '.hu-rec #huDot{background:var(--err);animation:huPulse 1s steps(2,jump-none) infinite}.hu-play #huDot{background:var(--ok);animation:huPulse 1s steps(2,jump-none) infinite}'
  ].join('\n');
  document.head.appendChild(css);

  var panel = el('div', 'panel'); panel.id = 'hu';
  var hd = el('div', 'hd'); hd.appendChild(document.createTextNode('HUELLA ' + (HU.rev || '') + ' · WHAT AND WHERE ')); var hdR = el('span', 'r'); hdR.id = 'huMeta'; hd.appendChild(hdR); panel.appendChild(hd);
  var bd = el('div', 'bd'); panel.appendChild(bd);
  var row = el('div', 'row'); row.id = 'huTop';
  function button(id, label, sub) { var b = el('button'); b.type = 'button'; b.id = id; b.appendChild(el('span', '', label)); if (sub) b.appendChild(el('span', 'sub', sub)); row.appendChild(b); return b; }
  var bRec = button('huRec', 'RECORD', 'STARTS AT ONCE'), bPlay = button('huPlay', 'PLAY', 'STARTS AT ONCE'), bStop = button('huStop', 'STOP', 'OR ANY OF F1–F11'), bCopy = button('huCopy', 'COPY MACRO', 'JSON'), bClear = button('huClear', 'CLEAR', '');
  /* OVERLAY, on a row of its own under the macro's: on or off; and beside it how large its numbers are - one size less,
     how tall a digit stands on the screen, one size more */
  var row2 = el('div', 'row'); row2.id = 'huOverRow';
  var bOver = el('button'); bOver.type = 'button'; bOver.id = 'huOver'; bOver.appendChild(el('span', '', 'OVERLAY')); bOver.appendChild(el('span', 'sub', 'OFF')); row2.appendChild(bOver);
  var wOver = (function () {
    var w = el('div', 'hu-wait'), less = el('button', '', '−'), lab = el('span', 'hu-wl'), more = el('button', '', '+');
    less.type = more.type = 'button'; less.id = 'huOverLess'; more.id = 'huOverMore'; lab.id = 'huOverSize';
    less.setAttribute('aria-label', 'Smaller print on the overlay'); more.setAttribute('aria-label', 'Larger print on the overlay');
    w.appendChild(less); w.appendChild(lab); w.appendChild(more); row2.appendChild(w);
    less.addEventListener('click', function () { setSize(-1); }); more.addEventListener('click', function () { setSize(1); });
    return { less: less, lab: lab, more: more };
  })();
  /* and which kind of window it is: one every click goes through, or one that is in every picture of the screen */
  var bThru = el('button'); bThru.type = 'button'; bThru.id = 'huOverThru'; bThru.appendChild(el('span', '', 'CLICKS GO THROUGH')); bThru.appendChild(el('span', 'sub', '')); row2.appendChild(bThru);
  bThru.addEventListener('click', function () { var o = st.overlay || (st.overlay = {}); o.solid = !o.solid; keepOver('solid=' + (o.solid ? 1 : 0)); });
  /* whether each thing is given the name the software itself has for it; and whether those names are listed in a table
     of their own - and in what order */
  var bNames = el('button'); bNames.type = 'button'; bNames.id = 'huOverNames'; bNames.appendChild(el('span', '', 'NAMES')); bNames.appendChild(el('span', 'sub', '')); row2.appendChild(bNames);
  bNames.addEventListener('click', function () { var o = st.overlay || (st.overlay = {}); o.names = !o.names; keepOver('names=' + (o.names ? 1 : 0)); });
  var bKey = el('button'); bKey.type = 'button'; bKey.id = 'huOverKey'; bKey.appendChild(el('span', '', 'LEGEND')); bKey.appendChild(el('span', 'sub', '')); row2.appendChild(bKey);
  bKey.addEventListener('click', function () { var o = st.overlay || (st.overlay = {}); o.legend = ((o.legend || 0) + 1) % 3; keepOver('legend=' + o.legend); });
  /* and whether the program may walk the pointer over what has no name, to read what comes up. This one the browser
     does not remember: a program that moves the mouse of itself as it starts would be nobody's idea of a tool */
  var bHover = el('button'); bHover.type = 'button'; bHover.id = 'huOverHover'; bHover.appendChild(el('span', '', 'HOVER')); bHover.appendChild(el('span', 'sub', '')); row2.appendChild(bHover);
  bHover.addEventListener('click', function () { var o = st.overlay || (st.overlay = {}); o.hover = !o.hover; o.walk = o.hover ? 'hand' : ''; keepOver('hover=' + (o.hover ? 1 : 0)); });
  function setSize(by) {
    var o = st.overlay || (st.overlay = {}), v = clamp((o.size || 0) + by, o.min || 0, typeof o.max === 'number' ? o.max : 5);
    o.size = v; o.px = (o.pxs || [])[v];
    keepOver('size=' + v);
  }
  function keepOver(ask) {                                  /* the program is told, and this browser remembers for the next time the program starts */
    overSet = Date.now();
    try { localStorage.setItem('huella-overlay-2', JSON.stringify({ size: st.overlay.size, solid: !!st.overlay.solid, names: !!st.overlay.names, legend: st.overlay.legend || 0 })); } catch (e) {}
    api('/api/overlay?' + ask, null);
    draw();
  }
  /* HALO, on a row of its own: whether the corners are listened for; the halo put up, or taken down, from here -
     for a first look at it, or where the corners cannot be got to; and whether it is to be in pictures of the screen */
  var row3 = el('div', 'row'); row3.id = 'huHaloRow';
  function haloButton(id, label) { var b = el('button'); b.type = 'button'; b.id = id; b.appendChild(el('span', '', label)); b.appendChild(el('span', 'sub', '')); row3.appendChild(b); return b; }
  var bHalo = haloButton('huHalo', 'HALO'), bHaloUp = haloButton('huHaloUp', 'PUT IT UP'), bHaloShow = haloButton('huHaloShow', 'HALO IN SCREENSHOTS');
  bHalo.addEventListener('click', function () { api('/api/halo?on=' + (st.halo && st.halo.on ? 0 : 1), null); });
  bHaloUp.addEventListener('click', function () { api('/api/halo?up=' + (st.halo && st.halo.up ? 0 : 1), null); });
  bHaloShow.addEventListener('click', function () { api('/api/halo?show=' + (st.halo && st.halo.show ? 0 : 1), null); });
  /* The four moves, and what they leave. SCOPE and LOCK can be asked for here as on the halo, and begin at once: this
     page is in front then, so they are for a screen where it stands beside the program and not over it. With them
     CLEAR ALL, which wipes the slate: the legend, every routine, every list, and what the walk has learnt of names.
     Under them, in one box, the legend and every routine, as COPY takes them; under that the box a list of commands
     is pasted into, and LOAD; and every routine and every list, each with its name, the first of what it does, SEND,
     and a way to throw it away. */
  var kitBox = el('div'); kitBox.id = 'huKit';
  var kitRow = el('div', 'row'); kitRow.id = 'huKitRow'; kitBox.appendChild(kitRow);
  function kitButton(parent, id, label) { var b = el('button'); b.type = 'button'; b.id = id; b.appendChild(el('span', '', label)); b.appendChild(el('span', 'sub', '')); parent.appendChild(b); return b; }
  var bScope = kitButton(kitRow, 'huScope', 'SCOPE'), bLock = kitButton(kitRow, 'huLock', 'LOCK'), bKitCopy = kitButton(kitRow, 'huKitCopy', 'COPY LEGEND + ROUTINES'), bKitClear = kitButton(kitRow, 'huKitClear', 'CLEAR ALL');
  var kitArmed = 0;                                         /* when CLEAR ALL was first tapped: a second tap within four seconds wipes the slate */
  var kitHead = el('div'); kitHead.id = 'huKitHead'; kitBox.appendChild(kitHead);
  var kitText = el('textarea'); kitText.id = 'huKitText'; kitText.readOnly = true; kitText.spellcheck = false; kitText.wrap = 'off'; kitText.setAttribute('aria-label', 'The legend and the routines, as they are copied'); kitBox.appendChild(kitText);
  var routBox = el('div'); routBox.id = 'huRoutines'; kitBox.appendChild(routBox);
  var loadText = el('textarea'); loadText.id = 'huLoadText'; loadText.spellcheck = false; loadText.wrap = 'off'; loadText.placeholder = 'PASTE A LIST OF COMMANDS HERE, THEN LOAD'; loadText.setAttribute('aria-label', 'A list of commands to load'); kitBox.appendChild(loadText);
  var loadRow = el('div', 'row'); loadRow.id = 'huLoadRow'; kitBox.appendChild(loadRow);
  var bLoad = kitButton(loadRow, 'huLoad', 'LOAD');
  var loadErr = el('div'); loadErr.id = 'huLoadErr'; kitBox.appendChild(loadErr);
  var listBox = el('div'); listBox.id = 'huLists'; kitBox.appendChild(listBox);
  bScope.addEventListener('click', function () { var sc = (st.kit && st.kit.scope) || {}; api('/api/scope?on=' + (sc.on || sc.arming ? 0 : 1), null); });
  bLock.addEventListener('click', function () { var lk = (st.kit && st.kit.lock) || {}; api('/api/lock?on=' + (lk.on ? 0 : 1), null); });
  bKitCopy.addEventListener('click', function () {
    var t = (st.kit && st.kit.text) || '';
    navigator.clipboard.writeText(t).then(function () { flash(bKitCopy, 'COPIED'); }, function () { kitText.focus(); kitText.select(); flash(bKitCopy, 'SELECTED — CTRL+C COPIES IT'); });
  });
  bKitClear.addEventListener('click', function () {         /* two taps, as for the steps */
    if (Date.now() - kitArmed < 4000) { kitArmed = 0; loadText.value = ''; api('/api/kit?clear=all', null); return; }
    kitArmed = Date.now(); draw(); setTimeout(draw, 4100);
  });
  bLoad.addEventListener('click', function () {
    api('/api/load', loadText.value).then(function (r) { return r.json(); }).then(function (a) { if (a && a.ok) loadText.value = ''; }, function () {});
  });
  var dropArmed = { id: 0, at: 0 }, openLists = {};         /* which long lists are opened out */
  function listRow(l, off) {                                /* one routine, or one list */
    var r = el('div', 'hu-list'), name = el('input'), sendB = el('button'), drop = el('button');
    r.appendChild(el('span', 'hu-t ' + (l.from === 'lock' ? 'lk' : 'ld'), l.from === 'lock' ? 'ROUTINE' : 'LIST'));
    name.type = 'text'; name.className = 'hu-name'; name.value = l.name; name.maxLength = 40; name.dataset.id = l.id; name.setAttribute('aria-label', 'What it is called');
    name.addEventListener('change', function () { api('/api/list?id=' + l.id + '&name=' + encodeURIComponent(name.value), null); });
    name.addEventListener('keydown', function (e) { if (e.key === 'Enter') name.blur(); });
    sendB.type = 'button'; sendB.className = 'hu-send'; sendB.dataset.id = l.id; sendB.appendChild(el('span', '', 'SEND')); sendB.appendChild(el('span', 'sub', l.n + ' COMMAND' + (l.n === 1 ? '' : 'S')));
    sendB.disabled = off;
    sendB.addEventListener('click', function () { api('/api/send?id=' + l.id, null); });
    var hot = dropArmed.id === l.id && Date.now() - dropArmed.at < 4000;
    drop.type = 'button'; drop.className = 'hu-drop' + (hot ? ' no' : ''); drop.dataset.id = l.id; drop.appendChild(el('span', '', hot ? 'TAP AGAIN' : 'THROW AWAY')); drop.disabled = off;
    drop.addEventListener('click', function () {             /* two taps, as for the steps */
      if (dropArmed.id === l.id && Date.now() - dropArmed.at < 4000) { dropArmed = { id: 0, at: 0 }; api('/api/list?id=' + l.id + '&drop=1', null); return; }
      dropArmed = { id: l.id, at: Date.now() }; draw(); setTimeout(draw, 4100);
    });
    r.appendChild(name); r.appendChild(sendB); r.appendChild(drop);
    if (l.n <= 6) r.appendChild(el('span', 'hu-k', l.lines.join('\n')));
    else {                                                  /* a long one: its first lines, and the whole of it to be opened - what is sent can be read first */
      var all = el('details', 'hu-k'), sum = el('summary', '', l.lines.slice(0, 3).join(' · ') + ' … ALL ' + l.n + ' COMMANDS');
      all.dataset.id = l.id; all.open = !!openLists[l.id];
      all.addEventListener('toggle', function () { openLists[l.id] = all.open; });
      all.appendChild(sum); all.appendChild(el('div', '', l.lines.join('\n') + (l.n > l.lines.length ? '\n… AND ' + (l.n - l.lines.length) + ' MORE' : '')));
      r.appendChild(all);
    }
    return r;
  }
  /* what the strip says while one of the four moves is on */
  function kitSays(m, arm) {
    var k = st.kit || {}, sc = k.scope || {}, sn = k.send || {}, lk = k.lock || {};
    if (sc.arming) return 'SCOPE STARTS IN A MOMENT — PUT THE RIGHT WINDOW IN FRONT';
    if (sc.on) return (sc.says || 'SCOPE') + ' — THE POINTER GOES ROUND WHAT HAS NO NAME: LET THE MOUSE AND THE KEYS BE · ESC OR ANY OF F1–F11 STOPS IT';
    if (m === 'play' && sn.on) return 'SENDING “' + sn.name + '” — ' + Math.min((sn.i || 0) + 1, sn.n || 1) + ' OF ' + (sn.n || 1) + ' · ESC OR ANY OF F1–F11 STOPS IT';
    if (m === 'rec' && lk.on) return arm ? 'LOCK STARTS IN ' + arm + ' — PUT THE RIGHT WINDOW IN FRONT · ANY OF F1–F11 CALLS IT OFF' : 'LOCKING A ROUTINE — ' + (lk.n || 0) + ' SO FAR · THE HALO’S 2 ENDS IT, OR ANY OF F1–F11';
    return '';
  }
  var legacy = el('div'); legacy.id = 'huLegacy'; legacy.textContent = 'THE MACRO, AS BEFORE: RECORD AND PLAY BY WHAT THE READER SEES · THE OVERLAY: FOR LOOKING INTO WHAT THE READER MAKES OF A SCREEN';
  bd.appendChild(row3);
  bd.appendChild(kitBox);
  var strip = el('div'); strip.id = 'huStrip'; var sL = el('span'), sR = el('span'), sT = el('span'), dot = el('span'); dot.id = 'huDot';
  sL.appendChild(dot); sL.appendChild(sT); strip.appendChild(sL); strip.appendChild(sR); bd.appendChild(strip);
  bd.appendChild(legacy);
  bd.appendChild(row);
  bd.appendChild(row2);
  /* the answers to a held run: shown only while one is held. The same two are on the bar. */
  var askRow = el('div', 'row'); askRow.id = 'huAsk'; askRow.style.display = 'none';
  [['huAgain', 'LOOK AGAIN', 'FOR THIS STEP', 'again'], ['huNext', 'NEXT STEP', 'THIS ONE IS DONE, OR NOT NEEDED', 'skip']].forEach(function (a) {
    var b = el('button'); b.type = 'button'; b.id = a[0]; b.appendChild(el('span', '', a[1])); b.appendChild(el('span', 'sub', a[2]));
    b.addEventListener('click', function () {
      if (a[3] === 'again') pageAgain = true;              /* said here: this page is in front, and the look that follows allows for that */
      api('/api/gate?answer=' + a[3], null).then(function (r) { if (!r.ok) pageAgain = false; });
    });
    askRow.appendChild(b);
  });
  bd.appendChild(askRow);
  var stepsBox = el('div'); stepsBox.id = 'huSteps'; bd.appendChild(stepsBox);
  var vw = el('div'); vw.id = 'huView'; var cv = el('canvas'); cv.id = 'huCv'; cv.width = 16; cv.height = 9; vw.appendChild(cv); bd.appendChild(vw);
  var help = el('div', 'note'); bd.appendChild(help);
  help.appendChild(el('p', '', 'RECORD starts a recording at once. Click, scroll and type through the job in any window, then press any function key, F1 to F11, to end it. While a recording is on nothing the mouse or the keyboard does is left out. Each click — with the left button, the right, or the wheel pressed down — is kept as WHAT it landed on — read by LINCE off the last frame the camera took before the click — and WHERE. A click on nothing LINCE knows is tied to the nearest print with its offset, or, with none close by, kept as a bare point. What is typed between two clicks is kept as one step, key by key; Shift, Ctrl, Alt or Win held down for a click stay with that click. Every click is a click of its own: two in quick succession are kept, and played back, as two.'));
  help.appendChild(el('p', '', 'PLAY starts a run at once. It looks for each WHAT on the screen as it is now and clicks it there, wherever its window has moved to; it waits up to ' + (WAIT_MS / 1000) + ' s for a thing to show up. If it does not, the run is not stopped: it is held at that step and you are asked. Click the thing yourself: your next click with that step’s button counts as the step — nothing about the step is changed — and the run goes on. Or LOOK AGAIN once the screen is as it should be, NEXT STEP to pass the step over, or STOP. A held step that types waits for one of those three. While a run is held the keyboard is yours, the function keys and Esc included. What was typed is typed again, on the same rhythm, into whatever window has the keyboard by then. Any function key, F1 to F11, stops a run, and so does Esc. Nothing on the mouse starts a run: a click of the wheel is a click. Clicks and keys on this page are never recorded. Primary screen only.'));
  help.appendChild(el('p', '', 'A turn of the wheel is kept as a step of its own: where the cursor stood, what stood under it, which way the wheel went and how far, counted in notches of an ordinary wheel. Moves of the wheel that follow one another closely, all one way, over one spot, are one step, and so is a move that comes while the page is still on its way from the last; a pause, a change of direction or a cursor that has moved off begins another — so a page read a screenful at a time is a row of turns, and the wait before each is how long that screenful was looked at. Ctrl, Shift or Alt held while the wheel turns stay with the turn. With each turn up or down the program keeps how far the page went for it, in pixels, measured off the screen: the wheel says how far it was turned, and only the screen says what that did. On a run the wheel is turned over the same point once the screen has come to rest, and turned on, or back, until the page has gone as far as it did in the recording — whatever a notch is worth in the program under the cursor that day. A page that does not move is tried twice more. What came of it is written on the step: how far the page went, and whether that is what was recorded. A turn that follows a click or typing waits as long as it waited in the recording, up to ' + (WAIT_MS / 1000) + ' s, for the page to be there. A turn is not aimed at a thing and never holds a run.'));
  help.appendChild(el('p', '', 'A left press that travels before it lets go is kept as a selection: where it began, where it let go, and the print LINCE read between the two — its reading of the screen, not the program’s own idea of what is selected. On a run the selection is made again. A press of the right button or of the wheel is a click wherever it comes up.'));
  help.appendChild(el('p', '', 'Once a recording is done, every step below has a field for a note: what the step is, why it is done. Write one where it is needed and leave the rest empty. Nothing asks for a note while a recording is on.'));
  var wheelNote = el('p', ''); wheelNote.id = 'huWheel'; help.appendChild(wheelNote);
  var spotNote = el('p', ''); spotNote.id = 'huSpots'; help.appendChild(spotNote);
  help.appendChild(el('p', '', 'While a run is on, a bar of HUELLA’s own stands along the bottom of the screen: the step in hand, what it is, STOP, and RESTART, which begins the run again at step 1 after the wait set under PLAY. It never takes the keyboard. MOVE sends it to the top of the screen and back, and it gets out of the way by itself when the hands have to click where it stands. To put it anywhere else, double-click the right mouse button during a run and then left-click where it should go. When a run is held, LOOK AGAIN and NEXT STEP are on the bar as well as here.'));
  var barNote = el('p', ''); barNote.id = 'huBar'; help.appendChild(barNote);
  help.appendChild(el('p', '', 'OVERLAY puts what the reader makes of the screen on the screen itself: a box round every zone it finds, and beside the box the x,y of its middle, in real pixels of this screen. Nothing on it can be pressed. It is there for whoever, or whatever, looks at this screen next: a program that works a desktop from screenshots has, in every picture it takes, where the things to click are and the numbers to click them by. It is switched on and off here and nowhere else, and it starts switched off. While it is on the camera looks at the screen and every frame is read, as for a recording. A mark stands only while the screen round it is as it was read: where the screen changes the mark comes down at once, and the next reading puts it up again where its thing stands now. Where things stand close together, some go without their number. While a recording or a run is on the overlay stands aside, and comes back when that is over. And while the mouse is on the move the overlay is out of its way: it is still on, nothing of it is drawn, and it is back a moment after the mouse has come to rest, with the screen as it is then. A pointer set down somewhere in one go, which is how most programs place it, is not a mouse on the move, and leaves the overlay where it is. − and + set how large the print is: how tall a digit stands on this screen.'));
  help.appendChild(el('p', '', 'NAMES: a thing that prints nothing of its own — a tool drawn as a picture, a square of colour — has a name all the same, the one its program gives Windows for those who have the screen read to them, and most often the one on the little label that comes up when the mouse rests on it. With NAMES at YES the program asks Windows for that name and writes it after the number, with the keys that work the thing where its program says which. A name is written only where there is room for it: no name costs any mark its number. The asking is done by a second copy of this program, so that a program slow to answer holds nothing up here; some programs — a browser, for one — switch on their own aids for screen readers when they are first asked, and are a little slower for it. LEGEND puts up one table of every thing that has a name, each with the number that clicks it, in the largest part of the screen where nothing stands: A TO Z, or AS THEY STAND on the screen, top to bottom. Where things stand too close for their names, the legend has them. It steps aside for a moment whenever anything is pressed, typed, turned or moved, so that nothing can come up under it unseen.'));
  help.appendChild(el('p', '', 'HOVER: most programs keep what a button is for behind the mouse — rest the pointer on it and a small label comes up, or a line at the foot of the window says what it does — and tell Windows nothing. With HOVER on, the program does what a person would: while your hands are off the mouse and the keys it puts the pointer on each thing that prints nothing and still has no name, waits, and reads what comes up. That is the thing’s name from then on, on its plate and in the legend. It moves on the moment a label has stopped changing; a thing that shows nothing is given up after a second or two, and every thing that looks the same as it is passed over. No place is rested on twice: where the pointer has been it does not go again until something is pressed, typed or turned — by you, or by a run — because nothing else puts another thing in a place. A screen nobody touches is gone round once; to have it gone round afresh, switch HOVER off and on. A picture of the screen on the screen — a preview, a screen being shared — is told from the screen and left alone, and so is a picture that moves. A name is words: a line of figures that comes up is a meter or a clock, and is not taken for one. Only the pointer moves: nothing is pressed, typed or turned — outside a run the program cannot press anything. It goes round a few things at a time, with the marks off the screen so that nothing is in a label’s way, and puts the pointer back where it found it. Touch the mouse or a key and it stops there and then; it goes on when they have been let be for a few seconds. It is the one thing here that moves the mouse outside a run, so it is never on of itself: it is switched on here, each time the program starts.'));
  help.appendChild(el('p', '', 'The overlay can be one of two kinds of window, and CLICKS GO THROUGH says which. YES, which is how it starts: a click, or a turn of the wheel, goes to whatever is under the overlay as if the overlay were not there — marks and all. Most ways of taking a picture of the screen have that kind of window in the picture; the plainest way can leave it out — on Windows 10 it does — and some programs that take screenshots still use that one. NO: the overlay is in every picture of the screen, however it is taken — but where it has a mark it is a window like any other: a click or a turn of the wheel that falls exactly on a line of a box or on a number stops there, and where print stands in close lines the lines of the boxes fill most of the room between them. If a program’s screenshots do not show the overlay, set this to NO. Either way the point a number names is left clear: a click sent to that point lands on the thing itself.'));
  var overNote = el('p', ''); overNote.id = 'huOverNote'; help.appendChild(overNote);
  help.appendChild(el('p', '', 'The HALO is HUELLA’s own controls, on the screen, round the pointer. Put the pointer in a corner of the screen, any of the four: a ring comes up round the pointer with four keys written on it, and goes where the pointer goes. A corner again puts it away; and if you had come to the corner for what is in it, the click you make there puts the halo away as it goes through. Nothing on it is pressed with the mouse: every click goes through it to whatever is under it. While it is up the keyboard is the halo’s: a key that is on it does what it says, any other key puts it away, and neither reaches the program in front. Shift, Ctrl, Alt and Win are never the halo’s; a key pressed under Ctrl or Alt goes to the program in front and puts the halo away; one pressed under Win leaves it up. At an edge of the screen its keys stop, all together and whole, while the ring goes on to the edge.'));
  help.appendChild(el('p', '', 'Its keys are the four moves, in the order they are made. 1 SCOPE: the program looks over one window — the one in front, if 1 is pressed with the pointer still in a corner; the one the pointer was moved into, if it was moved first. It puts the pointer on each thing there that prints nothing and has no name, reads what comes up, and presses nothing; let the mouse be while it goes — Esc, or any of F1 to F11, stops it. All the while a ring goes with the pointer and says what SCOPE is doing: reading the screen, which thing of how many it is on, how many it has named — or what it is waiting for. It says at the pointer how it ended: done, with how many named; nothing new, where the legend came out as it was; nothing found to name; or, in red, that it was held up, and by what. Then it puts the pointer back where it found it. What it leaves is the LEGEND: every named thing of that window, with the point that clicks it. A SCOPE that is done makes the legend afresh; one that found nothing to name, or never got to read the screen, leaves the legend there was. 2 LOCK: a recording of one thing you show the program how to do. The halo goes away and the keyboard is yours; a red ring stays round the pointer with a counter that fills. A corner and 2 again ends it, and the halo asks what the routine is called: type a name, and Enter. Each click of a routine that fell on a thing of the legend is kept as that thing, by its name. 3 LOAD: a list of commands on the clipboard is taken in. 4 SEND: what there is to send comes up in place of the four keys, each under a figure; the figure sends it. The hands then do what the list says, one line after the other, with nothing read and nothing looked for. Esc, or any of F1 to F11, stops it.'));
  help.appendChild(el('p', '', 'COPY LEGEND + ROUTINES copies the box below it: the legend, and every routine, one command to a line — and, at its head, how a list is written: every command there is, and LIST and END to put round them. That is what a chat is given, with what is wanted. What it writes back — commands in the same form — goes on the clipboard and in with the halo’s 3, or into the box under LOAD. A line that cannot be read is said, with its number, and then nothing of the list is kept. A routine or a list can be given another name here, sent from here, and thrown away with two taps. CLEAR ALL, tapped twice, wipes the slate: the legend, every routine and every list — and what SCOPE had learnt of names, so the next SCOPE goes round every thing afresh. What is asked for on this page begins at once, with this page in front: SCOPE, LOCK and SEND from here are for a screen where the page stands beside the program, not over it. SCOPE is not begun from a page that is on the screen it would read.'));
  help.appendChild(el('p', '', 'While the halo is up the camera looks and every frame is read, as for the overlay. Over the ring the halo says what the pointer is on: the thing of the legend, by its name and the x,y that clicks it, with a box round it — or, where the legend has nothing there, what the reader makes of the thing: its kind, its print and its x,y. Over nothing that is known it says where the pointer is.'));
  help.appendChild(el('p', '', 'The halo is for whoever sits at this machine, and the reader must not read it: Windows is told to leave it out of every picture of the screen, so no screenshot shows it and no program that records the screen has it. HALO IN SCREENSHOTS at YES puts it in them, for showing it to somebody — and then this program’s own camera has it too: no frame is taken while it is up, nothing is read for it, and it comes down for a recording.'));
  var haloNote = el('p', ''); haloNote.id = 'huHaloNote'; help.appendChild(haloNote);
  help.appendChild(el('p', '', 'While a recording or a run is on — the wait before it included — F1 to F11 belong to HUELLA: Windows hands them to it and to no other program, alone or with Shift, Ctrl or Alt held. The rest of the time they are ordinary keys. They are never part of a macro. F12 is left alone. Nothing else on the keyboard or the mouse is ever HUELLA’s own.'));
  var rowNote = el('p', ''); rowNote.id = 'huRow'; help.appendChild(rowNote);
  help.appendChild(el('p', '', 'Everything typed while recording is kept in the macro as it was typed — a password included.'));
  var fileNote = el('p', ''); help.appendChild(fileNote);
  var host = $('zone'); host.parentNode.insertBefore(panel, host);
  document.title = (HU.mark || 'HUELLA') + ' ' + (HU.rev || '') + ' · ' + document.title;

  bRec.addEventListener('click', function () { api('/api/rec?on=' + (st.mode === 'rec' ? 0 : 1), null); });      /* the program has the wait */
  bPlay.addEventListener('click', function () { api('/api/play?on=1', null); });
  bOver.addEventListener('click', function () { api('/api/overlay?on=' + (st.overlay && st.overlay.on ? 0 : 1), null); });
  bStop.addEventListener('click', function () { api('/api/stop', null); });
  bCopy.addEventListener('click', function () {
    api('/api/macro').then(function (r) { return r.text(); }).then(function (t) { return navigator.clipboard.writeText(t); }).then(function () { flash(bCopy, 'COPIED'); }, function () { flash(bCopy, 'COULD NOT COPY'); });
  });
  var armed = 0;
  bClear.addEventListener('click', function () {                       /* two taps to throw the steps away */
    if (Date.now() - armed < 4000) { armed = 0; api('/api/clear', null); draw(); return; }
    armed = Date.now(); draw(); setTimeout(draw, 4100);
  });
  function flash(b, word) { var s = b.firstChild, t = s.textContent; s.textContent = word; setTimeout(function () { s.textContent = t; }, 1000); }
  function dead(msg) { gone = true; note = msg; [bRec, bPlay, bStop, bClear, bCopy, bOver, bThru, wOver.less, wOver.more, bHalo, bHaloUp, bHaloShow, bScope, bLock, bKitCopy, bKitClear, bLoad].forEach(function (b) { b.disabled = true; }); draw(); }

  function sgn(v) { return (v < 0 ? '−' : '+') + Math.abs(v); }
  function clip(s, n) { return s.length > n ? s.slice(0, n - 1) + '…' : s; }
  function say(w) {
    var s = w.text ? '"' + w.text + '"' : w.type + ' ' + w.near;
    if (w.phrase) s += '  in  "' + clip(w.phrase, 70) + '"';
    if (w.kind === 'near') s += '  ' + sgn(w.dx) + ', ' + sgn(w.dy);
    if (w.of > 1) s += '  · ' + (w.nth + 1) + ' OF ' + w.of + ' ON SCREEN';
    return s;
  }
  function draw() {
    var n = st.steps.length, m = st.mode, arm = m === 'rec' && st.arm > 0 ? Math.ceil(st.arm / 1000) : 0;   /* arm: seconds until a recording that was asked for begins */
    var busy = !!(st.kit && st.kit.scope && (st.kit.scope.on || st.kit.scope.arming));                     /* SCOPE has the pointer, or is about to: nothing else is begun, and the overlay is left to it */
    document.documentElement.classList.toggle('hu-rec', m === 'rec'); document.documentElement.classList.toggle('hu-play', m === 'play');
    document.documentElement.dataset.huella = m;
    bRec.setAttribute('aria-pressed', m === 'rec' ? 'true' : 'false'); bRec.firstChild.textContent = m === 'rec' ? (arm ? 'STARTING' : 'RECORDING') : 'RECORD';
    bRec.disabled = gone || m === 'play' || busy; bPlay.disabled = gone || m !== 'idle' || !n || busy; bStop.disabled = gone || m === 'idle'; bClear.disabled = gone || m !== 'idle' || !n; bCopy.disabled = gone || !n;
    var o = st.overlay || {}, sd = o.on && m === 'idle' ? hud.said : null;      /* the overlay: on or off, and what the program last said stands */
    bOver.setAttribute('aria-pressed', o.on ? 'true' : 'false'); bOver.disabled = gone || busy;
    bOver.lastChild.textContent = !o.on ? (o.quit ? 'OFF · SWITCHED ITSELF OFF' : 'OFF') : o.err ? 'ON · NOT ON THE SCREEN' : m !== 'idle' ? 'ON · BACK WHEN THIS IS OVER' : o.dark ? 'ON · NOT DRAWN: SCOPE IS READING' : o.shut ? 'ON · OUT OF THE MOUSE’S WAY' : sd ? 'ON · ' + sd.boxes + (sd.boxes === 1 ? ' BOX' : ' BOXES') : 'ON · READING';
    wOver.lab.textContent = 'TYPE ' + (o.px || 10) + ' PX'; wOver.less.disabled = gone || !(o.size > o.min); wOver.more.disabled = gone || !(o.size < o.max);
    bNames.setAttribute('aria-pressed', o.names ? 'true' : 'false'); bNames.disabled = gone || busy;
    bNames.lastChild.textContent = !o.names ? 'NO · NUMBERS ONLY' : o.nameless ? 'YES · NONE TO BE HAD' : 'YES · WHAT THE SOFTWARE CALLS IT';
    bKey.setAttribute('aria-pressed', o.legend ? 'true' : 'false'); bKey.disabled = gone || busy;
    bHover.setAttribute('aria-pressed', o.hover ? 'true' : 'false'); bHover.disabled = gone || busy;
    bHover.lastChild.textContent = !o.hover ? 'OFF' : !o.names ? 'ON · WANTS NAMES' : !o.on ? 'ON · WANTS THE OVERLAY' : m !== 'idle' ? 'ON · BACK WHEN THIS IS OVER'
      : o.walk === 'go' ? 'ON · AT ' + Math.min((o.walkAt || 0) + 1, o.walkOf || 1) + ' OF ' + (o.walkOf || 1) : o.walk === 'hand' ? 'ON · WAITING FOR HANDS OFF' : o.walk === 'spent' ? 'ON · NOTHING LEFT TO TRY' : 'ON · WAITING';
    bKey.lastChild.textContent = !o.legend ? 'OFF' : (o.legend === 1 ? 'A TO Z' : 'AS THEY STAND') + (!o.on || m !== 'idle' ? '' : !o.names ? ' · WANTS NAMES' : o.table === 'no room' ? ' · NO ROOM FOR IT' : o.table === 'aside' ? ' · STEPPED ASIDE' : o.table === 'up' ? ' · UP' : '');
    bThru.setAttribute('aria-pressed', o.solid ? 'false' : 'true'); bThru.disabled = gone;
    bThru.lastChild.textContent = o.solid ? 'NO · IT IS IN EVERY SCREENSHOT' : 'YES · SOME SCREENSHOTS LEAVE IT OUT';
    overNote.textContent = o.quit && !o.on ? 'The overlay switched itself off: ' + o.quit + '.'
      : o.err && o.on ? 'The overlay is on but could not be put on the screen: ' + o.err + '.'
      : !sd ? ''
      : 'The last reading found ' + sd.boxes + ' zone' + (sd.boxes === 1 ? '' : 's') + ': each has its box, ' + sd.numbers + ' of them with ' + (sd.numbers === 1 ? 'its number' : 'their numbers') + (sd.bare ? '; for ' + sd.bare + ' there was no room' : '') + '. A box stands only where the screen is still as it was read.'
        + (o.names && o.nameless ? ' There are no names to be had: ' + o.nameless + '.' : o.names && o.named ? ' ' + o.named + ' of them ' + (o.named === 1 ? 'has a name' : 'have names') + (o.learnt ? ' - given by the software, or read off what came up under the pointer.' : ' the software gave.') : '')
        + (o.hover && o.learnt ? ' Since the program started the pointer has read ' + o.learnt + ' name' + (o.learnt === 1 ? '' : 's') + ' that way.' : '')
        + (o.hover && o.alike ? ' ' + o.alike + (o.alike === 1 ? ' thing looks' : ' things look') + ' the same as one that showed nothing, and ' + (o.alike === 1 ? 'is' : 'are') + ' passed over.' : '')
        + (o.hover && o.pics ? ' ' + o.pics + (o.pics === 1 ? ' place holds a picture, not a thing' : ' places hold pictures, not things') + ' - of this screen, or moving. ' + (o.pics === 1 ? 'It is' : 'They are') + ' left alone.' : '')
        + (o.seen === true ? ' This program’s own camera has the overlay in its picture, and puts back what stands under each mark before the frame is read.' : o.seen === false ? ' This program’s own camera does not have the overlay in its picture.' : '');
    var hl = st.halo || {};                                           /* the halo: listened for or not, up or not */
    bHalo.setAttribute('aria-pressed', hl.on ? 'true' : 'false'); bHalo.disabled = gone;
    bHalo.lastChild.textContent = hl.err ? 'NOT ON THE SCREEN' : hl.up ? 'UP · ANY KEY NOT ON IT PUTS IT AWAY' : !hl.on ? 'OFF · THE CORNERS ARE NOT LISTENED FOR' : m === 'play' ? 'BACK WHEN THE RUN IS OVER' : 'ON · THE POINTER IN ANY CORNER OF THE SCREEN';
    bHaloUp.firstChild.textContent = hl.up ? 'TAKE IT DOWN' : 'PUT IT UP'; bHaloUp.disabled = gone || (!hl.up && !hl.may);
    bHaloUp.lastChild.textContent = hl.up ? 'OR ANY KEY NOT ON IT' : hl.may ? 'WITHOUT A CORNER' : hl.err ? 'IT CANNOT BE SHOWN HERE' : m === 'play' ? 'NOT DURING A RUN' : 'NOT DURING A RECORDING';
    bHaloShow.setAttribute('aria-pressed', hl.seen ? 'true' : 'false'); bHaloShow.disabled = gone || !!hl.blind;
    bHaloShow.lastChild.textContent = hl.leak ? 'YES · THIS WINDOWS DID NOT LEAVE IT OUT' : hl.blind ? 'YES · THIS WINDOWS CANNOT LEAVE IT OUT' : hl.show ? 'YES · NOTHING IS READ WHILE IT IS UP' : 'NO · THE READER NEVER SEES IT';
    haloNote.textContent = hl.err ? 'The halo could not be put on the screen on this machine: ' + hl.err + '.'
      : hl.blind ? (hl.leak ? 'Windows was asked to leave the halo out of pictures of the screen, and this program found it in its own.' : 'This Windows cannot leave the halo out of pictures of the screen.') + ' So it is a plainer thing here: no frame is taken while it is up, it says nothing of what is under the pointer, nothing is by the pointer while SCOPE reads, and it comes down for a recording — end one with a function key.'
      : hl.missed ? 'The last time the halo took the keyboard, another program already had ' + hl.missed + ' of its keys. Those work the halo as they should, but that program gets them as well.' : '';
    /* the four moves, and what they have left */
    var k = st.kit || {}, sc = k.scope || {}, lk = k.lock || {}, lg = k.legend || [], rs = k.routines || [], ls = k.lists || [];
    bScope.setAttribute('aria-pressed', busy ? 'true' : 'false'); bScope.disabled = gone || (!busy && m !== 'idle');
    bScope.firstChild.textContent = busy ? 'STOP SCOPE' : 'SCOPE';
    /* while it is on: what SCOPE itself says it is doing, as it says it by the pointer - without the name the button already has */
    var doing = String(sc.says || '').replace(/^SCOPE:? ?/, '').replace(/^(\d+ OF \d+)/, 'AT $1');
    bScope.lastChild.textContent = sc.arming ? 'STARTS IN A MOMENT' : sc.on ? (doing || 'READING THE SCREEN') : sc.msg ? sc.msg : lg.length ? lg.length + ' NAMED' : 'MAKES THE LEGEND';
    bLock.setAttribute('aria-pressed', lk.on ? 'true' : 'false'); bLock.disabled = gone || busy || (!lk.on && m !== 'idle');
    bLock.firstChild.textContent = lk.on ? (arm ? 'STARTING' : 'END LOCK') : 'LOCK';
    bLock.lastChild.textContent = lk.on ? (arm ? 'IN ' + arm + ' S' : (lk.n || 0) + ' SO FAR') : 'ONE ROUTINE';
    bKitCopy.disabled = gone; bKitCopy.lastChild.textContent = lg.length + ' NAMED · ' + rs.length + ' ROUTINE' + (rs.length === 1 ? '' : 'S');
    var some = lg.length + rs.length + ls.length > 0 || !!sc.msg, wipe = Date.now() - kitArmed < 4000 && some && m === 'idle' && !busy;
    bKitClear.disabled = gone || m !== 'idle' || busy || !some; bKitClear.classList.toggle('no', wipe);
    bKitClear.firstChild.textContent = wipe ? 'TAP AGAIN TO CLEAR' : 'CLEAR ALL';
    bKitClear.lastChild.textContent = wipe ? lg.length + ' NAMED · ' + rs.length + ' ROUTINE' + (rs.length === 1 ? '' : 'S') + ' · ' + ls.length + ' LIST' + (ls.length === 1 ? '' : 'S') : 'LEGEND · ROUTINES · LISTS';
    kitHead.textContent = 'LEGEND + ROUTINES' + (k.title ? ' · ' + clip(k.title, 60) : '') + (k.scopeAt ? ' · SCOPED ' + k.scopeAt : '');
    if (kitText.value !== (k.text || '')) kitText.value = k.text || '';
    bLoad.disabled = gone || m !== 'idle' || busy; bLoad.lastChild.textContent = (k.load && k.load.msg) || 'WHAT A CHAT WROTE BACK';
    loadErr.textContent = ((k.load && k.load.errs) || []).join('\n');
    if (!(document.activeElement && document.activeElement.className === 'hu-name')) {      /* left as they are while a name is being written */
      var off = gone || m !== 'idle' || busy;
      routBox.textContent = ''; listBox.textContent = '';
      rs.forEach(function (l) { routBox.appendChild(listRow(l, off)); });
      ls.slice().reverse().forEach(function (l) { listBox.appendChild(listRow(l, off)); });
    }
    var hot = Date.now() - armed < 4000 && !bClear.disabled;
    bClear.classList.toggle('no', hot); bClear.firstChild.textContent = hot ? 'TAP AGAIN TO CLEAR ' + n + ' STEP' + (n === 1 ? '' : 'S') : 'CLEAR';
    hdR.textContent = (m === 'rec' ? 'RECORDING' : m === 'play' ? 'PLAYING' : 'IDLE') + ' · ' + n + ' STEP' + (n === 1 ? '' : 'S');
    /* the strip: what the reader is doing */
    var rate = stats.times.length > 1 ? (stats.times.length - 1) / ((stats.times[stats.times.length - 1] - stats.times[0]) / 1000) : 0;
    sT.textContent = gone && !note ? 'THE PROGRAM IS NOT ANSWERING — IS IT STILL RUNNING?' : note ? note : kitSays(m, arm) ? kitSays(m, arm) : st.camera === 'no picture' ? 'THE CAMERA GETS NO PICTURE OF THE SCREEN' : m === 'idle' ? (ran.msg || (st.last && st.last.msg) || (st.overlay && st.overlay.on ? 'IDLE — THE OVERLAY IS ON: THE CAMERA IS LOOKING' : st.halo && st.halo.reads ? 'IDLE — THE HALO IS UP: THE CAMERA IS LOOKING' : 'IDLE — THE CAMERA IS OFF')) : (m === 'rec' ? (arm ? 'RECORDING STARTS IN ' + arm + ' — PUT THE RIGHT WINDOW IN FRONT · ANY OF F1–F11 CALLS IT OFF' : 'RECORDING — ANY OF F1–F11 ENDS IT') : run && run.hold ? 'STEP ' + (run.i + 1) + ' OF ' + n + (run.hold === 'NOT FOUND' ? ' IS NOT ON THE SCREEN — THE RUN IS HELD: YOUR NEXT ' + buttonWord(st.steps[run.i]) + ' CLICK COUNTS AS THIS STEP. OR LOOK AGAIN, OR GO ON WITH THE NEXT STEP' : ' HAS ONLY THIS PAGE TO TYPE INTO — THE RUN IS HELD, AND THE KEYBOARD AND MOUSE ARE YOURS: PUT IT RIGHT AND LOOK AGAIN, OR GO ON WITH THE NEXT STEP') : (ask || 'STEP ' + (run ? run.i + 1 : 1) + ' OF ' + n) + ' · ANY OF F1–F11 OR ESC STOPS IT');
    sR.textContent = stats.n ? st.screen[0] + ' × ' + st.screen[1] + ' · ' + stats.n + ' FRAMES READ · ' + stats.zones + ' ZONES · ' + stats.ms + ' MS' + (rate ? ' · ' + rate.toFixed(1) + ' / S' : '') : st.screen[0] + ' × ' + st.screen[1];
    fileNote.textContent = st.file ? 'The macro is also kept as a file: ' + st.file : '';
    var miss = st.row && st.row.missed || [];
    rowNote.textContent = !(st.row && st.row.ever) ? '' : !miss.length ? 'The last time the function keys were taken, all of them were.' : 'The last time the function keys were taken, another program already had ' + miss.slice(0, 8).join(', ') + (miss.length > 8 ? ' and ' + (miss.length - 8) + ' more' : '') + '. Those still end a recording or stop a run, but that program gets them as well.';
    wheelNote.textContent = st.wheel && st.wheel.err ? 'The last recording was made without the wheel: ' + st.wheel.err + '. Everything else was recorded as it should be; turns of the wheel were not.' : '';
    /* where a press of the mouse was put (r30): by what the hook heard of the button, or - where it heard nothing - by where the pointer had got to when the ears looked, as every press was until r29 */
    var late = st.spots ? st.spots.late : 0;
    spotNote.textContent = late > 0 ? 'Since the program was started, ' + late + (late === 1 ? ' press of the mouse, or letting go of one, was' : ' presses of the mouse, or lettings go, were') + ' put where the pointer had got to when the program looked, and ' + st.spots.heard + ' where the button was heard. A stroke put the first way may end a little off where the hand ended it.' : '';
    barNote.textContent = st.bar && st.bar.err ? 'The bar could not be put on the screen on this machine: ' + st.bar.err + '. A run that is held is answered here.' : st.bar && st.bar.seen && st.bar.rect && st.bar.rect[2] ? 'On this Windows the camera sees the bar too. What is read where the bar stands is left out, so a thing under the bar is not found until the bar is moved.' : '';
    askRow.style.display = run && run.hold ? '' : 'none';
    /* the steps. Left as they are while a note is being written on one of them: making the list again would take the field away */
    if (!(document.activeElement && document.activeElement.className === 'hu-note')) {
      stepsBox.textContent = '';
      if (!n) stepsBox.appendChild(el('div', 'hu-step', 'NO STEPS YET'));
      st.steps.forEach(function (s, i) {
        var r = el('div', 'hu-step' + (run && run.i === i ? ' now' : ''));
        r.appendChild(el('div', 'hu-n', String(i + 1)));
        var b = el('div', 'hu-b'), w = s.what, k = s.keys, to = s.to, wl = s.wheel;
        if (k) { b.appendChild(el('span', 'hu-t ky', 'KEYS')); b.appendChild(document.createTextNode(s.typed)); }
        else if (!s.read || (to && !to.read)) b.appendChild(el('span', 'hu-t rd', 'READING'));
        else if (to) {                                      /* a selection: where it began, where it let go, the print between */
          b.appendChild(el('span', 'hu-t sl', 'SELECT'));
          b.appendChild(document.createTextNode((w ? say(w) : s.x + ', ' + s.y) + '   →   ' + (to.what ? say(to.what) : to.x + ', ' + to.y)));
          b.appendChild(el('span', 'hu-s', s.sel ? '“' + clip(s.sel, 260) + '”' : 'NO PRINT READ BETWEEN THE TWO ENDS'));
        }
        else if (wl) {                                      /* a turn of the wheel: which way and how far, and what the cursor stood over */
          b.appendChild(el('span', 'hu-t wh', 'WHEEL'));
          b.appendChild(document.createTextNode(turn(wl) + (went(s) ? '  ·  ' + went(s) : '') + '   over   ' + (w ? say(w) : s.x + ', ' + s.y + '  —  nothing recognised there')));
        }
        else if (!w) { b.appendChild(el('span', 'hu-t at', 'AT')); b.appendChild(document.createTextNode(s.x + ', ' + s.y + '  —  nothing recognised there: the point itself')); }
        else { b.appendChild(el('span', 'hu-t ' + w.kind, w.kind.toUpperCase())); b.appendChild(document.createTextNode(say(w))); }
        if (m === 'idle') {                                 /* its note: to be written or changed here, once the recording is done */
          var f = el('input', 'hu-note'); f.type = 'text'; f.value = s.note || ''; f.maxLength = 2000;
          f.placeholder = 'NOTE — WHAT IS THIS STEP, AND WHY? LEAVE EMPTY IF IT NEEDS NONE'; f.setAttribute('aria-label', 'Note on step ' + (i + 1));
          f.addEventListener('change', function () { api('/api/note', { id: s.id, note: f.value }); });
          f.addEventListener('keydown', function (ev) { if (ev.key === 'Enter') f.blur(); });
          f.addEventListener('blur', function () { setTimeout(draw, 0); });
          b.appendChild(f);
        }
        else if (s.note) b.appendChild(el('span', 'hu-k', 'NOTE · ' + s.note));
        b.appendChild(el('span', 'hu-k', (k ? ['TYPED', k.length + (k.length === 1 ? ' PRESS' : ' PRESSES')] : wl ? [w && w.type ? w.type.toUpperCase() : '', ((s.mods || []).concat('wheel').join(' + ')).toUpperCase(), wl.n + (wl.n === 1 ? ' MOVE' : ' MOVES') + ' IN ' + wl.ms + ' MS', s.x + ', ' + s.y] : [w && w.type ? w.type.toUpperCase() : '', ((s.mods || []).concat(s.button).join(' + ') + (to ? ' drag' : ' click') + (s.count > 1 ? ' ×' + s.count : '')).toUpperCase(), s.x + ', ' + s.y + (to ? ' → ' + to.x + ', ' + to.y : '')]).concat(s.win ? clip(s.win, 60) : '').filter(Boolean).join(' · ')));
        r.appendChild(b);
        if (ran.tok >= 0 && ran.did[i]) r.appendChild(el('div', 'hu-r ' + (ran.did[i] === 'SKIPPED' ? 'sk' : ran.did[i] === 'BY HAND' ? 'bh' : ran.cls && ran.cls[i] || 'ok'), ran.did[i]));
        else if (ran.tok >= 0 && ran.fail === i) r.appendChild(el('div', 'hu-r no', k ? 'NOT TYPED' : 'NOT FOUND'));
        stepsBox.appendChild(r);
      });
    }
    paint();
  }

  /* the last frame read, with what LINCE made of it and where the last click fell. Only drawn while someone can see it. */
  function paint() {
    var res = view, key = lastId + ':' + markN;
    if (document.hidden || !res || !res.rgba || painted === key) return;
    painted = key;
    var W = res.W, H = res.H, cw = Math.min(W, Math.round((vw.clientWidth || 600) * (window.devicePixelRatio || 1))), ch = Math.round(cw * H / W), s = cw / W;
    if (!off || off.width !== W || off.height !== H) { off = document.createElement('canvas'); off.width = W; off.height = H; }
    off.getContext('2d').putImageData(new ImageData(new Uint8ClampedArray(res.rgba.buffer, res.rgba.byteOffset, W * H * 4), W, H), 0, 0);
    cv.width = cw; cv.height = ch;
    var g = cv.getContext('2d'); g.imageSmoothingQuality = 'high'; g.drawImage(off, 0, 0, W, H, 0, 0, cw, ch);
    g.lineWidth = 1;
    for (var i = 0; i < res.zones.length; i++) { var z = res.zones[i]; g.strokeStyle = COL[z.type] || '#555555'; g.strokeRect(Math.round(z.x0 * s) + 0.5, Math.round(z.y0 * s) + 0.5, Math.max(1, Math.round(z.w * s)), Math.max(1, Math.round(z.h * s))); }
    if (mark) {
      var x = mark.x * s, y = mark.y * s, r = 14, far = mark.x2 != null;
      if (mark.box) { g.strokeStyle = '#1A1A1A'; g.lineWidth = 3; g.strokeRect(mark.box[0] * s - 3, mark.box[1] * s - 3, (mark.box[2] - mark.box[0] + 1) * s + 6, (mark.box[3] - mark.box[1] + 1) * s + 6); }
      [['#FFFFFF', 5], [far ? '#6D28D9' : '#B3261E', 2]].forEach(function (p) {      /* a cross where the click fell; for a selection, a line from it to a second cross where it let go */
        g.strokeStyle = p[0]; g.lineWidth = p[1]; g.beginPath();
        g.moveTo(x - r, y); g.lineTo(x + r, y); g.moveTo(x, y - r); g.lineTo(x, y + r);
        if (far) { var x2 = mark.x2 * s, y2 = mark.y2 * s; g.moveTo(x, y); g.lineTo(x2, y2); g.moveTo(x2 - r, y2); g.lineTo(x2 + r, y2); g.moveTo(x2, y2 - r); g.lineTo(x2, y2 + r); }
        g.stroke();
      });
    }
  }
  document.addEventListener('visibilitychange', function () { if (!document.hidden) { painted = null; draw(); } });

  /* a tab that holds a lock is not put to sleep by the browser while it waits for the camera */
  try { if (navigator.locks) navigator.locks.request('huella-' + CLIENT, function () { return new Promise(function () {}); }); } catch (e) {}

  window.HUELLA.whatAt = whatAt; window.HUELLA.aim = aim; window.HUELLA.between = between; window.HUELLA.reads = reads; window.HUELLA.state = function () { return st; };
  window.HUELLA.view = function () { return view; }; window.HUELLA.read = function () { return { n: stats.n, q: stats.q, frame: lastId }; };      /* the newest reading, and how many there have been: for whoever tests this page */
  draw();
  loop();
})();
