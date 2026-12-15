/* TV komutlarını tanır (model değil, sabit kalıplar) ve sonucu beş dilde yazar.
   Hem TV'deki uygulama hem telefon sayfası kullanır. Tanınmayan her şey normal sohbet olarak modele gider. */
var TVCMD = (function () {
  var FOLD = { 'ı': 'i', 'ş': 's', 'ğ': 'g', 'ü': 'u', 'ö': 'o', 'ç': 'c', 'â': 'a', 'î': 'i', 'û': 'u', 'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
    'à': 'a', 'ä': 'a', 'á': 'a', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ñ': 'n', 'ß': 'ss', 'œ': 'oe', '’': "'", '‘': "'", '`': "'" };
  function fold(s) {
    s = String(s || '').replace(/İ/g, 'i').toLowerCase().replace(/̇/g, '');
    var o = '';
    for (var i = 0; i < s.length; i++) { var c = s.charAt(i); o += FOLD[c] != null ? FOLD[c] : c; }
    return o.replace(/[.!,;:¡¿]+/g, ' ').replace(/\s+/g, ' ').trim();
  }
  var R = [
    ['screen_off', /^(ekrani? (kapat|kapa)|screen off|turn (the )?screen off|turn off (the )?screen|bildschirm (aus|ausschalten)|schalte den bildschirm aus|eteins l'? ?ecran|ecran eteint|eteindre l'? ?ecran|apaga (la )?pantalla|apagar (la )?pantalla)$/],
    ['screen_on', /^(ekrani? ac|screen on|turn (the )?screen on|turn on (the )?screen|bildschirm (an|ein|einschalten)|schalte den bildschirm (an|ein)|allume l'? ?ecran|allumer l'? ?ecran|enciende (la )?pantalla|encender (la )?pantalla)$/],
    ['unmute', /^(sesi? geri ac|sessizden cik|sessizi (kapat|kaldir)|unmute|ton (an|ein)|stummschaltung aus|remets le son|reactive le son|quita (el )?silencio|activa (el )?sonido)$/],
    ['mute', /^(sesi? kapat|sessize al|sessiz|mute|stumm|stummschalten|ton aus|coupe le son|couper le son|sourdine|silencio|silencia|silenciar)$/],
    ['vol_up', /^(sesi? (biraz )?(daha )?(ac|artir|arttir|yukselt)|volume up|turn (it |the volume )?up|louder|lauter|mach lauter|monte le son|augmente le son|plus fort|sube (el )?volumen|sube el sonido|mas alto|mas volumen)$/],
    ['vol_down', /^(sesi? (biraz )?(daha )?(kis|azalt|dusur)|volume down|turn (it |the volume )?down|quieter|leiser|mach leiser|baisse le son|diminue le son|moins fort|baja (el )?volumen|baja el sonido|mas bajo|menos volumen)$/],
    ['volume', /^(ses (kac|ne|seviyesi|seviyesi kac|kacta)|sesin seviyesi( ne| kac)?|what'?s the volume|volume level|current volume|wie laut( ist es)?|lautstarke\?*|quel (est le )?volume|que volumen|cual es el volumen)\?*$/]
  ];
  var VOLW = /(^| )(ses|sesi|sesin|volume|lautstarke|volumen)( |$)/;
  var OPEN = [
    /^(.{1,30}?)(?:'[a-z]{1,4})? (ac|acar misin|baslat|gec|calistir)$/,          // tr: "youtube'u ac", "ps5'e gec", "netflix ac"
    /^(?:open|launch|start|switch to|go to|change to|put on) (?:the )?(.{1,30})$/,   // en
    /^(?:offne|starte|wechsle (?:zu|auf)|schalte (?:auf|zu)|geh zu) (.{1,30})$/,     // de
    /^(.{1,30}) (?:offnen|starten)$/,                                                // de
    /^(?:ouvre|lance|passe (?:sur|a)|mets) (.{1,30})$/,                              // fr
    /^(?:abre|abrir|inicia|cambia a|pon|ir a) (.{1,30})$/                            // es
  ];
  // parse: komutsa {cmd, arg, n} döner, değilse null.
  function parse(text) {
    var s = fold(text);
    if (!s || s.length > 40 || s.split(' ').length > 6) return null;
    var q = /\?$/.test(s);
    var b = s.replace(/\?+$/, '').trim();
    for (var i = 0; i < R.length; i++) {
      if (q && R[i][0] !== 'volume') continue;
      if (R[i][1].test(R[i][0] === 'volume' ? s : b)) return { cmd: R[i][0] };
    }
    if (q && !/acar misin$/.test(b)) return null;
    var n = b.match(/(\d{1,3})/);
    if (n && VOLW.test(b) && b.length <= 32 && !/(kademe|adim|step|stufe|cran|paso|dakika|minute|saat)/.test(b)) return { cmd: 'vol_set', n: Math.min(100, parseInt(n[1], 10)) };
    if (/^(ses|sesi|ekran|ekrani|volume|screen)( |$)/.test(b)) return null;
    for (var j = 0; j < OPEN.length; j++) {
      var m = b.match(OPEN[j]);
      if (m) {
        var a = m[1].replace(/'.*$/, '').trim();
        if (a && a.split(' ').length <= 3 && !/^(bunu|onu|sunu|it|this|that|es|das|le|la|ca|esto|eso)$/.test(a)) return { cmd: 'open', arg: a };
      }
    }
    return null;
  }
  var S = {
    tr: { vol: 'Ses {v}.', muted: 'Ses kapalı.', mute: 'Ses kapatıldı.', unmute: 'Ses açıldı ({v}).', off: 'Ekran kapatıldı. Açmak için kumandada bir tuşa bas ya da telefondan “ekranı aç” yaz.', on: 'Ekran açıldı.', open: '{n} açılıyor.',
      e_off: 'TV komutları ayarlardan kapalı.', e_phone: 'Telefondan TV komutları ayarlardan kapalı. TV’de Ayarlar’dan açabilirsin.', e_fail: 'TV bu komutu yapamadı: {d}', cf: 'Ekran kapatılsın mı? Ses açık kalır.', cf_yes: 'Ekranı kapat', cf_no: 'Vazgeç', cf_cancel: 'Vazgeçildi.', cf_phone: 'TV’nin ekranı kapatılsın mı?' },
    en: { vol: 'Volume {v}.', muted: 'Sound is muted.', mute: 'Sound muted.', unmute: 'Sound on ({v}).', off: 'Screen turned off. Press any button on the remote, or type “screen on” on your phone, to turn it back on.', on: 'Screen turned on.', open: 'Opening {n}.',
      e_off: 'TV commands are turned off in Settings.', e_phone: 'TV commands from the phone are turned off. You can turn them on in Settings on the TV.', e_fail: 'The TV could not do that: {d}', cf: 'Turn off the screen? The sound keeps playing.', cf_yes: 'Turn off screen', cf_no: 'Cancel', cf_cancel: 'Cancelled.', cf_phone: 'Turn off the TV screen?' },
    de: { vol: 'Lautstärke {v}.', muted: 'Ton ist stumm.', mute: 'Ton stummgeschaltet.', unmute: 'Ton an ({v}).', off: 'Bildschirm aus. Drücke eine Taste auf der Fernbedienung oder schreibe „Bildschirm an“ am Handy, um ihn wieder einzuschalten.', on: 'Bildschirm an.', open: '{n} wird geöffnet.',
      e_off: 'TV-Befehle sind in den Einstellungen ausgeschaltet.', e_phone: 'TV-Befehle vom Handy sind ausgeschaltet. Du kannst sie in den Einstellungen am TV einschalten.', e_fail: 'Der TV konnte das nicht ausführen: {d}', cf: 'Bildschirm ausschalten? Der Ton läuft weiter.', cf_yes: 'Bildschirm aus', cf_no: 'Abbrechen', cf_cancel: 'Abgebrochen.', cf_phone: 'Den TV-Bildschirm ausschalten?' },
    fr: { vol: 'Volume {v}.', muted: 'Le son est coupé.', mute: 'Son coupé.', unmute: 'Son rétabli ({v}).', off: 'Écran éteint. Appuyez sur une touche de la télécommande ou écrivez « allume l’écran » sur le téléphone pour le rallumer.', on: 'Écran allumé.', open: 'Ouverture de {n}.',
      e_off: 'Les commandes TV sont désactivées dans les réglages.', e_phone: 'Les commandes TV depuis le téléphone sont désactivées. Vous pouvez les activer dans les réglages de la TV.', e_fail: 'La TV n’a pas pu le faire : {d}', cf: 'Éteindre l’écran ? Le son continue.', cf_yes: 'Éteindre l’écran', cf_no: 'Annuler', cf_cancel: 'Annulé.', cf_phone: 'Éteindre l’écran de la TV ?' },
    es: { vol: 'Volumen {v}.', muted: 'El sonido está silenciado.', mute: 'Sonido silenciado.', unmute: 'Sonido activado ({v}).', off: 'Pantalla apagada. Pulsa un botón del mando o escribe «enciende la pantalla» en el móvil para volver a encenderla.', on: 'Pantalla encendida.', open: 'Abriendo {n}.',
      e_off: 'Los comandos de TV están desactivados en Ajustes.', e_phone: 'Los comandos de TV desde el móvil están desactivados. Puedes activarlos en Ajustes de la TV.', e_fail: 'La TV no pudo hacerlo: {d}', cf: '¿Apagar la pantalla? El sonido sigue.', cf_yes: 'Apagar pantalla', cf_no: 'Cancelar', cf_cancel: 'Cancelado.', cf_phone: '¿Apagar la pantalla de la TV?' }
  };
  function t(l, k, v) { var s = (S[l] || S.en)[k] || S.en[k]; if (v) for (var x in v) s = s.split('{' + x + '}').join(v[x]); return s; }
  // say: sunucunun yanıtını ({ok, res, code, detail}) bir cümleye çevirir.
  function say(c, r, l) {
    if (!r || !r.ok) {
      var code = r && r.code;
      if (code === 'off') return t(l, 'e_off');
      if (code === 'phone_off') return t(l, 'e_phone');
      return t(l, 'e_fail', { d: (r && (r.detail || r.code)) || '?' });
    }
    var x = r.res || {};
    switch (c.cmd) {
      case 'mute': return t(l, 'mute');
      case 'unmute': return t(l, 'unmute', { v: x.volume != null ? x.volume : '?' });
      case 'screen_off': return t(l, 'off');
      case 'screen_on': return t(l, 'on');
      case 'open': return t(l, 'open', { n: x.title || c.arg });
    }
    if (x.muted && c.cmd === 'volume') return t(l, 'muted');
    return t(l, 'vol', { v: x.volume != null ? x.volume : '?' });
  }
  return { parse: parse, say: say, t: t, fold: fold };
})();
if (typeof module !== 'undefined') module.exports = TVCMD;
