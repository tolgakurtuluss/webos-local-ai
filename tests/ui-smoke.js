// Arayüz duman testi: gerçek relay + sahte motor + jsdom. Kullanım: node tests/ui-smoke.js <port> <admin.token> <lang>
const { JSDOM } = require('jsdom');
const fs = require('fs');
const path = require('path');
const [port, tokFile, lang] = process.argv.slice(2);
const app = path.resolve(__dirname, '../app/index.html');
const TOK = fs.readFileSync(tokFile, 'utf8').trim();
const errs = [];
const store = { port, lang: lang || 'en' };
const dom = new JSDOM(fs.readFileSync(app, 'utf8'), {
  runScripts: 'dangerously', pretendToBeVisual: true, url: 'file://' + app, resources: 'usable',
  beforeParse(w) {
    Object.defineProperty(w, 'localStorage', { value: { getItem: k => store[k] || null, setItem: (k, v) => { store[k] = String(v); } } });
    w.fetch = (u, o) => fetch(u, o); w.TextDecoder = TextDecoder; w.AbortController = AbortController;
    w.EventSource = function () { this.close = () => {}; };
    w.alert = m => errs.push('alert: ' + m);
    w.PalmServiceBridge = function () { this.call = u => setTimeout(() => this.onservicecallback(JSON.stringify({ returnValue: true, running: true, adminToken: u.endsWith('/status') ? TOK : '' })), 5); };
    w.addEventListener('error', e => errs.push('error: ' + e.message));
    w.Element.prototype.scrollIntoView = function () {};
  }
});
const w = dom.window, d = w.document, sleep = ms => new Promise(r => setTimeout(r, ms));
const txt = id => d.getElementById(id).textContent.replace(/\s+/g, ' ').trim();
function check(name, ok, info) { console.log((ok ? 'ok   ' : 'FAIL ') + name + (info ? '  ' + info : '')); if (!ok) errs.push(name); }
(async () => {
  for (let i = 0; i < 40 && !d.getElementById('boot').hidden; i++) await sleep(250);
  check('boot', d.getElementById('boot').hidden);
  check('brand', d.querySelector('.brand h1').textContent === 'YEREL');
  d.getElementById('in').value = 'selam';
  d.getElementById('f').dispatchEvent(new w.Event('submit', { cancelable: true }));
  await sleep(1500);
  check('chat streams', /Merhaba dünya/.test(txt('log')), txt('log').slice(0, 60));
  check('chat saved', JSON.parse(store.chat || '{}').v.length === 2);
  // TV komutları: model yerine relay yapar (sahte luna-send), ekranı kapatmak onay ister.
  const say = (m) => { d.getElementById('in').value = m; d.getElementById('f').dispatchEvent(new w.Event('submit', { cancelable: true })); };
  say(lang === 'tr' ? 'Sesi kıs' : 'volume down');
  await sleep(800);
  check('tv command', new RegExp(lang === 'tr' ? 'Ses 6\\.' : 'Volume 6\\.').test(txt('log')) && !/Merhaba dünya.*Merhaba dünya/.test(txt('log')), txt('log').slice(-60));
  say(lang === 'tr' ? 'Ekranı kapat' : 'screen off');
  await sleep(300);
  const cf = d.querySelectorAll('.cfm button');
  check('screen off asks first', cf.length === 2 && d.activeElement === cf[1]);
  cf[1].click();
  await sleep(200);
  check('screen off cancelled', !d.querySelector('.cfm') && JSON.parse(store.chat).v.length === 6, txt('log').slice(-40));
  // Telefonda tam sohbet: telefonun canlı akışı TV'deki sohbeti görmeli.
  const info = await fetch('http://127.0.0.1:' + port + '/api/info', { headers: { 'X-Yerel-Admin': TOK } }).then(r => r.json());
  const ptok = new URL(info.url).searchParams.get('t');
  const ac = new AbortController();
  const pr = await fetch('http://127.0.0.1:' + port + '/api/phone/events?t=' + ptok, { signal: ac.signal });
  const rd = pr.body.getReader(); let buf = '';
  while (!buf.includes('\n\n')) { const q = await rd.read(); if (q.done) break; buf += new TextDecoder().decode(q.value); }
  ac.abort();
  const snap = JSON.parse((buf.split('\n').find(l => l.startsWith('data: ')) || 'data: {}').slice(6));
  check('phone sees chat', snap.type === 'snap' && (snap.msgs || []).some(m => m.role === 'user' && m.text === 'selam') &&
    (snap.msgs || []).some(m => m.role === 'bot' && m.done && /Merhaba dünya/.test(m.text)), JSON.stringify(snap).slice(0, 120));
  const bad = await fetch('http://127.0.0.1:' + port + '/api/phone/events?t=wrong');
  check('phone wrong code refused', bad.status === 403);
  for (const tab of ['models', 'diag', 'api', 'set']) {
    d.querySelector('#nav [data-tab=' + tab + ']').click();
    await sleep(tab === 'diag' ? 2200 : 1200);
    check('tab ' + tab, d.getElementById('t-' + tab).textContent.length > 100 && d.getElementById('qrcard').hidden);
  }
  check('storage card', /MB|GB/.test(txt('storecard')), txt('storecard').slice(0, 60));
  check('no errors', errs.length === 0, errs.join(' | '));
  process.exit(errs.length ? 1 : 0);
})();
