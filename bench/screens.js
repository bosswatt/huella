// The stand-in screens: small pages drawn by the browser, so the print on them is print as a screen shows it.
const base = (body) => `<!doctype html><meta charset="utf-8"><style>
 body{margin:0;background:#fff;color:#1a1a1a;font:16px/1.4 "Segoe UI",Arial,Helvetica,sans-serif}
 .top{height:56px;background:#f0f0f0;border-bottom:1px solid #ccc;display:flex;align-items:center;padding:0 24px;font-weight:700;font-size:18px}
 a{color:#1d4ed8;text-decoration:none;font-size:18px;font-weight:600}
 .list{position:absolute;left:60px;width:420px}.row{padding:14px 0;border-bottom:1px solid #ddd}
 .row small{display:block;color:#555;font-size:14px}
 button{font:600 15px "Segoe UI",Arial,sans-serif;padding:10px 22px;border:1px solid #1a1a1a;background:#fff;border-radius:4px}
 .pane{position:absolute;left:620px;width:560px}.pane h2{font-size:22px;margin:0 0 10px}.pane p{margin:0 0 10px}
</style>${body}`;

const rows = (names) => names.map((n, i) => `<div class="row"><a id="job${i}" href="#">${n}</a><small>Acme Power · Long Beach, CA</small></div>`).join('');
const pane = (top) => `<div class="pane" style="top:${top}px"><h2><span id="about">About the job</span></h2>
 <p id="p1">We are looking for a field engineer to commission battery energy storage systems across the west coast region.</p>
 <p id="p2">The role covers inverters, plant controllers and protection relays, with frequent travel to sites under construction.</p>
 <p id="p3">Candidates should be comfortable reading single line diagrams and working alongside electricians and operators.</p></div>`;
const list = (shift, names) => `<div class="top">Jobs</div><div style="position:absolute;left:60px;top:${84 + shift}px"><button id="showall">Show all</button></div>
 <div class="list" style="top:${150 + shift}px">${rows(names)}</div>${pane(150 + shift)}`;

// A desk for the overlay: things that stand close together - a row of icons - fields, a tick box, buttons, and a dark
// panel, where a mark has to show as well as it does on white.
const shapes = ['<circle cx="12" cy="12" r="8"/>', '<rect x="5" y="5" width="14" height="14"/>', '<path d="M12 4 20 20H4Z"/>', '<path d="M12 4v16M4 12h16"/>',
  '<path d="M5 5 19 19M19 5 5 19"/>', '<path d="M4 7h16M4 12h16M4 17h16"/>', '<path d="M4 12 10 18 20 6"/>', '<path d="M6 4v16l12-8Z"/>',
  '<circle cx="10" cy="10" r="6"/><path d="M15 15 20 20"/>', '<path d="M4 18V8l8 6 8-6v10Z"/>', '<rect x="4" y="6" width="16" height="12"/><path d="M4 10h16"/>', '<path d="M12 3v12M7 10l5 5 5-5M5 20h14"/>'];
const icons = (ink) => shapes.map((d, i) => `<svg id="ic${i}" viewBox="0 0 24 24" fill="none" stroke="${ink}" stroke-width="2">${d}</svg>`).join('');
const bigs = (ink) => [0, 8, 1, 7, 11, 2].map((n, i) => `<svg id="big${i}" viewBox="0 0 24 24" fill="none" stroke="${ink}" stroke-width="2">${shapes[n]}</svg>`).join('');
const dots = (list) => (list || []).map((d) => `<div style="position:absolute;left:${d[0]}px;top:${d[1]}px;width:${d[2]}px;height:${d[3]}px;background:${d[4]}"></div>`).join('');
const desk = (o = {}) => base(`<style>
 .tools{position:absolute;left:24px;top:72px;display:flex;gap:8px}.tools svg{width:24px;height:24px;display:block}
 .form{position:absolute;left:60px;top:124px;width:420px}.form label{display:block;font-size:14px;color:#555;margin:14px 0 6px}
 .box{position:relative;width:320px;height:40px;border:1px solid #1a1a1a;border-radius:4px;box-sizing:border-box;line-height:38px;padding:0 12px;color:#888}
 .caret{position:absolute;left:13px;top:9px;width:2px;height:20px;background:#1a1a1a}
 .tick{display:flex;align-items:center;gap:10px;margin:20px 0}.tick i{display:block;width:18px;height:18px;border:2px solid #1a1a1a;box-sizing:border-box}
 .solid{background:#1a1a1a;color:#fff}.form button{margin-right:10px}
 .night{position:absolute;left:620px;top:124px;width:560px;height:230px;background:#1e1e1e;color:#f0f0f0;padding:22px;box-sizing:border-box}
 .night h2{font-size:22px;margin:0 0 10px;color:#fff}.night p{margin:0 0 12px}.night button{background:#1e1e1e;color:#f0f0f0;border-color:#f0f0f0}
 .links{position:absolute;left:620px;top:396px}.links a{display:block;margin-bottom:14px}
 .toast{position:absolute;left:44px;top:590px;font-size:15px;font-weight:600;color:#1a1a1a}
 .more{position:absolute;left:24px;top:440px;display:flex;gap:8px}.more svg{width:24px;height:24px;display:block}
 .bigs{position:absolute;left:620px;top:540px;display:flex;gap:12px}.bigs svg{width:44px;height:44px;display:block}
 .blanks{position:absolute;left:24px;top:500px;display:flex;gap:14px}.blanks i{display:block;width:26px;height:26px;border:2px solid #7a7a7a;border-radius:6px;box-sizing:border-box;background:#ececec}
</style><div class="top">Desk</div><div class="tools">${icons(o.ink || '#1a1a1a')}</div>${o.twice ? '<div class="more">' + icons(o.ink || '#1a1a1a').replace(/id="ic(\d+)"/g, (m, n) => 'id="ic' + (12 + +n) + '"') + '</div>' : ''}${dots(o.dots)}${o.big ? '<div class="bigs">' + bigs(o.ink || '#1a1a1a') + '</div>' : ''}${o.blanks ? '<div class="blanks">' + [0, 1, 2, 3, 4, 5].map((n) => '<i id="bl' + n + '"></i>').join('') + '<i id="bl6" style="background:#dedede"></i></div>' : ''}${o.toast ? '<div class="toast"><span id="toast">Saved to disk</span></div>' : ''}
<div class="form"><label>Name</label><div class="box" id="name">${o.caret ? '<div class="caret"></div>' : ''}</div>
 <label>Email</label><div class="box" id="email">you@example.com</div>
 <div class="tick"><i id="tick"></i><span id="remember">Remember me</span></div>
 <button id="save" class="solid">Save</button><button id="cancel">Cancel</button>${o.more ? '<button id="delete">Delete</button>' : ''}</div>
<div class="night"><h2 id="night">Night shift</h2><p id="unit">${o.unit || 'Unit 2 has been offline since 02:14.'}</p><p>Inverter string B is holding at reduced output.</p><button id="ack">Acknowledge</button></div>
<div class="links"><a id="l1" href="#">Open the single line diagram</a><a id="l2" href="#">Relay settings</a><a id="l3" href="#">Shift handover notes</a></div>`);

module.exports = {
  a: base(list(0, ['Switchgear Engineer', 'Operations Engineer', 'Controls Engineer'])),      // the list as it is first seen
  b: base(list(100, ['Switchgear Engineer', 'Operations Engineer', 'Controls Engineer'])),    // the same, a hundred pixels further down the screen
  c: base(`<div class="top">Elsewhere</div><div class="pane" style="top:150px;left:60px"><h2>Nothing to see</h2><p>This page has none of the things the macro looks for.</p></div>`),
  d: base(list(0, ['Switchgear Engineer', 'Protection Engineer', 'Controls Engineer'])),      // the list without its second job
  e: desk(),                                                                                    // the desk
  f: desk({ unit: 'Unit 2 is back online.', more: true }),                                      // the desk with one line of the dark panel changed, and one more button
  g: desk({ caret: true }),                                                                     // the desk with a caret in its first field: a change of a few pixels
  h: desk({ ink: '#3a3a3a' }),                                                                  // the desk with its row of tools drawn in another ink: the same things, none of them looking as it did
  i: desk({ unit: 'Unit 2 is back online.', more: true, toast: true }),                         // desk f, and a line of print come up in its empty corner
  j: desk({ ink: '#2e2e2e', twice: true }),                                                     // the desk in a third ink, with a second row of the same tools lower down: more things without a name than one round goes to
  n: desk({ ink: '#2e2e2e', twice: true, dots: [[194, 447, 4, 4, '#2e2e2e']] }),                // the screen before last again, but for a blot on one thing of the second row: the same place, and no longer the same look
  p: desk({ ink: '#2e2e2e', twice: true, dots: [[68, 84, 1, 1, '#c9c9c4']] }),                  // the same again, but for a speck on the second tool of the first row: all but the same to look at, and by its pixels another thing
  q: desk({ ink: '#2e2e2e', twice: true, dots: [[66, 82, 4, 4, '#2e2e2e']] }),                  // and with a blot on that tool: no longer the same to look at
  s: desk({ ink: '#555555' }),                                                                  // the desk in a sixth ink
  r: desk({ ink: '#505050', big: true }),                                                       // and in a seventh, with a row of six large tools in its empty corner
  m: desk({ ink: '#3a3a3a', blanks: true }),                                                    // and in a fifth, with a row of six empty squares under the tools, each the same as the next - and a seventh a shade darker
  k: desk({ ink: '#444444' }),                                                                  // and in a fourth
};
