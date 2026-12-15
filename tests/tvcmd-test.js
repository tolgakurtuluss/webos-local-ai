// TV komutu tanıyıcısının testi: beş dilde komutlar tanınmalı, sıradan mesajlar modele gitmeli.
const T = require('../app/ui/tvcmd.js');
const yes = {
  'Sesi kıs': 'vol_down', 'sesi biraz daha aç': 'vol_up', 'Sesi 20 yap': 'vol_set:20', 'ses kaç?': 'volume', 'Sessize al': 'mute', 'sesi geri aç': 'unmute',
  'Ekranı kapat': 'screen_off', 'ekranı aç': 'screen_on', "YouTube'u aç": 'open:youtube', 'Netflix aç': 'open:netflix', "PS5'e geç": 'open:ps5',
  "HDMI 2'ye geç": 'open:hdmi 2', "youtube'u açar mısın?": 'open:youtube',
  'volume up': 'vol_up', 'turn it down': 'vol_down', 'set volume to 30': 'vol_set:30', 'mute': 'mute', 'screen off': 'screen_off', 'open YouTube': 'open:youtube', 'switch to HDMI 2': 'open:hdmi 2',
  'Lauter': 'vol_up', 'Lautstärke auf 25': 'vol_set:25', 'öffne Netflix': 'open:netflix', 'Bildschirm aus': 'screen_off',
  'monte le son': 'vol_up', 'coupe le son': 'mute', 'ouvre YouTube': 'open:youtube', "éteins l'écran": 'screen_off',
  'baja el volumen': 'vol_down', 'volumen 40': 'vol_set:40', 'abre Netflix': 'open:netflix', 'apaga la pantalla': 'screen_off'
};
const no = ['son 5 haber nedir', 'bana bir fıkra anlat', 'sesi açınca neden cızırtı oluyor?', 'Ekranı nasıl kapatırım?', 'bunu aç', 'Merhaba',
  '2+2 kaç?', 'start a story about cats', 'how do I turn the volume up on my laptop?', 'ses kaydı nasıl yapılır', 'kapat şunu'];
let bad = 0;
const fmt = c => c ? c.cmd + (c.n != null ? ':' + c.n : '') + (c.arg ? ':' + c.arg : '') : 'null';
for (const [m, want] of Object.entries(yes)) { const got = fmt(T.parse(m)); if (got !== want) { bad++; console.log('FAIL', JSON.stringify(m), got, '!=', want); } }
for (const m of no) { const got = T.parse(m); if (got) { bad++; console.log('FAIL', JSON.stringify(m), 'should go to the model, got', fmt(got)); } }
const ok = (c, r, l) => T.say(c, r, l);
const s = [ok({ cmd: 'vol_down' }, { ok: true, res: { volume: 6 } }, 'tr'), ok({ cmd: 'open', arg: 'ps5' }, { ok: true, res: { title: 'PS5' } }, 'en'),
  ok({ cmd: 'vol_up' }, { ok: false, code: 'phone_off' }, 'de'), ok({ cmd: 'mute' }, { ok: true, res: {} }, 'xx')];
const want = ['Ses 6.', 'Opening PS5.', 'TV-Befehle vom Handy sind ausgeschaltet. Du kannst sie in den Einstellungen am TV einschalten.', 'Sound muted.'];
s.forEach((x, i) => { if (x !== want[i]) { bad++; console.log('FAIL say', x, '!=', want[i]); } });
if (bad) { console.log(bad + ' hata'); process.exit(1); }
console.log('tüm TV komutu testleri geçti (' + (Object.keys(yes).length + no.length) + ' mesaj)');
