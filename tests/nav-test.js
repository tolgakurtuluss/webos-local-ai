// Kumanda gezinmesi testi (app/nav.js): jsdom'da yerleşim yok, bu yüzden her öğenin konumu elle verilir.
// Kullanım: NODE_PATH=<jsdom'un olduğu node_modules> node tests/nav-test.js
const { JSDOM } = require('jsdom');
const fs = require('fs');
const path = require('path');
const NAV = fs.readFileSync(path.resolve(__dirname, '../app/nav.js'), 'utf8');

const html = `<!DOCTYPE html><html><body>
<div id="app">
 <nav id="nav"><button id="n1" data-tab="chat" class="on">Sohbet</button><button id="n2" data-tab="models">Modeller</button><button id="n3" data-tab="set">Ayarlar</button></nav>
 <main>
  <section id="t-chat">
   <div id="log" tabindex="0"><div id="empty"><button id="c1" class="chip">A</button><button id="c2" class="chip">B</button></div></div>
   <form><input id="in"><button id="go">Gönder</button><button id="new">Yeni</button></form>
  </section>
  <section id="t-models" hidden><div id="local"><button id="m1">Kullan</button><button id="m2">Sil</button></div></section>
 </main>
</div>
<div id="boot" hidden><div id="bx"><button id="b1">Tekrar dene</button></div></div>
</body></html>`;

// [sol, üst, genişlik, yükseklik]
const R = {
  n1: [20, 200, 300, 60], n2: [20, 270, 300, 60], n3: [20, 340, 300, 60],
  log: [380, 40, 1500, 880], c1: [400, 400, 200, 60], c2: [620, 400, 200, 60],
  in: [380, 960, 1100, 70], go: [1500, 960, 160, 70], new: [1680, 960, 200, 70],
  m1: [400, 100, 200, 60], m2: [620, 100, 200, 60], b1: [860, 500, 200, 60]
};

let fail = 0;
function ok(name, cond, info) { console.log((cond ? 'ok   ' : 'FAIL ') + name + (info ? '  ' + info : '')); if (!cond) fail++; }

const dom = new JSDOM(html, { runScripts: 'outside-only', pretendToBeVisual: true });
const w = dom.window, d = w.document;
const hiddenUp = e => { for (let p = e; p && p.nodeType === 1; p = p.parentNode) if (p.hidden) return true; return false; };
w.Element.prototype.getBoundingClientRect = function () {
  const r = R[this.id] || [0, 0, 0, 0];
  return { left: r[0], top: r[1], width: r[2], height: r[3], right: r[0] + r[2], bottom: r[1] + r[3] };
};
w.Element.prototype.getClientRects = function () { return R[this.id] && !hiddenUp(this) ? [this.getBoundingClientRect()] : []; };
w.Element.prototype.scrollIntoViewIfNeeded = function () {};
const log = d.getElementById('log');
let logH = 880; // içerik yüksekliği; 880 = kaydırılamaz
Object.defineProperty(log, 'scrollHeight', { get: () => logH });
Object.defineProperty(log, 'clientHeight', { get: () => 880 });
w.tab = 'chat';
w.go = x => { w.tab = x; d.getElementById('t-chat').hidden = x !== 'chat'; d.getElementById('t-models').hidden = x !== 'models'; };
let exited = 0; w.PalmSystem = { platformBack: () => exited++ };
w.eval(NAV);

const $ = id => d.getElementById(id);
const key = c => d.activeElement.dispatchEvent(new w.KeyboardEvent('keydown', { keyCode: c, bubbles: true, cancelable: true }));
const L = 37, U = 38, Rt = 39, D = 40, BACK = 461;
const at = id => d.activeElement && d.activeElement.id === id;
const tick = () => new Promise(r => setTimeout(r, 0));

(async () => {
  // Odak yokken ilk tuş menüdeki açık sekmeye gider.
  d.body.focus(); key(D);
  ok('ilk tuş menüye odaklar', at('n1'), d.activeElement.id);
  key(D); ok('menüde aşağı', at('n2'));
  key(U); ok('menüde yukarı', at('n1'));
  key(Rt); ok('menüden sağa: içerik (sohbet kutusu kaydırılamazken öneri düğmesi)', at('c1'), d.activeElement.id);
  key(Rt); ok('öneriler arasında sağa', at('c2'));
  key(D); ok('öneriden aşağı: yazma alanı', at('in'), d.activeElement.id);
  key(U); ok('yazma alanından yukarı: öneri', at('c1') || at('c2'), d.activeElement.id);
  $('in').focus(); $('in').value = 'abc'; $('in').setSelectionRange(1, 1);
  const ev = new w.KeyboardEvent('keydown', { keyCode: Rt, bubbles: true, cancelable: true }); $('in').dispatchEvent(ev);
  ok('yazı içinde imleç ortadayken sağ tuş yazıda kalır', at('in') && !ev.defaultPrevented);
  $('in').setSelectionRange(3, 3); key(Rt); ok('imleç sondayken sağ: Gönder', at('go'));
  key(Rt); ok('Gönder → Yeni', at('new'));
  key(L); key(L); $('in').value = ''; key(L); ok('sola dönüş (boş yazma alanı): menü', at('n1') || at('n2') || at('n3'), d.activeElement.id);

  // Sohbet kutusu dolu: önce kaydırır, en alta gelince odağı bırakır.
  $('empty').remove(); logH = 1500; log.scrollTop = 0; log.focus();
  key(D); ok('sohbet kutusu aşağı kaydırır', at('log') && log.scrollTop === 160, String(log.scrollTop));
  log.scrollTop = 620; key(D); ok('en altta aşağı: yazma alanı', at('in'), d.activeElement.id);

  // Geri tuşu: menüye, sonra çıkış.
  $('in').focus(); key(BACK); ok('Geri: menüye', at('n1'));
  key(BACK); ok('menüdeyken Geri: uygulamadan çıkar', exited === 1);
  w.go('models'); $('n2').focus(); key(BACK); ok('başka sekmede Geri: Sohbet sekmesi', w.tab === 'chat' && at('n1'));

  // Yeniden çizimde odak korunur.
  w.go('models'); $('m2').focus();
  const box = $('local'); box.textContent = '';
  await tick();
  ['Kullan', 'Sil'].forEach((t, i) => { const b = d.createElement('button'); b.id = 'm' + (i + 1); b.textContent = t; box.appendChild(b); });
  await tick(); await tick();
  ok('liste yeniden çizilince aynı düğmeye döner', at('m2'), d.activeElement && d.activeElement.id);

  // Açılış ekranı açıkken yalnızca onun düğmeleri.
  $('boot').hidden = false; d.body.focus(); $('n1').blur(); key(D);
  ok('açılış ekranında odak oradaki düğmeye', at('b1'), d.activeElement.id);

  console.log(fail ? fail + ' BAŞARISIZ' : 'tüm kumanda testleri geçti');
  process.exit(fail ? 1 : 0);
})();
