// YEREL: Magic Remote (imleç) olmadan, kumandanın yön tuşlarıyla gezinme.
// - Yön tuşları odağı o yöndeki en yakın düğmeye/alana taşır (tarayıcının kendi gezinmesine güvenmeden).
// - Sohbet kutusu (#log) odaktayken yukarı/aşağı önce kaydırır, kenara gelince odağı bırakır.
// - Bir liste yeniden çizilince odak kaybolmaz, aynı (ya da en yakın) düğmeye geri döner.
// - Geri tuşu: önce menüye, sonra Sohbet sekmesine, en son uygulamadan çıkış.
(function () {
  var DIR = { 37: 'l', 38: 'u', 39: 'r', 40: 'd' }, BACK = 461, STEP = 160;

  function shown(e) {
    if (e.disabled || e.tabIndex < 0) return false;
    if (!e.getClientRects().length) return false;
    var s = window.getComputedStyle(e);
    return s.visibility !== 'hidden';
  }
  // Yalnızca kaydırmak için odaklanabilen kutular (#log gibi) kayacak bir şey yoksa atlanır.
  function scrollOnly(e) { return e.hasAttribute('tabindex') && !/^(BUTTON|INPUT|TEXTAREA|SELECT|A)$/.test(e.tagName); }
  function usable(e) { return shown(e) && !(scrollOnly(e) && e.scrollHeight <= e.clientHeight + 4); }
  function layer() { var b = document.getElementById('boot'); return b && !b.hidden ? b : (document.getElementById('app') || document.body); }
  function items(root) {
    var a = root.querySelectorAll('button,input,textarea,select,a[href],[tabindex]'), o = [];
    for (var i = 0; i < a.length; i++) if (usable(a[i])) o.push(a[i]);
    return o;
  }
  function rect(e) { return e.getBoundingClientRect(); }

  // Yöndeki en iyi aday: ilerleme mesafesi + yan kayma (yan kayma 3 kat cezalı).
  function best(cur, dir, list) {
    var c = rect(cur), win = null, ws = Infinity;
    for (var i = 0; i < list.length; i++) {
      var e = list[i];
      if (e === cur || e.contains(cur) || cur.contains(e)) continue;
      var r = rect(e), main, side;
      if (dir === 'd') { if (r.top < c.bottom - 5) continue; main = r.top - c.bottom; side = gap(r.left, r.right, c.left, c.right); }
      else if (dir === 'u') { if (r.bottom > c.top + 5) continue; main = c.top - r.bottom; side = gap(r.left, r.right, c.left, c.right); }
      else if (dir === 'r') { if (r.left < c.right - 5) continue; main = r.left - c.right; side = gap(r.top, r.bottom, c.top, c.bottom); }
      else { if (r.right > c.left + 5) continue; main = c.left - r.right; side = gap(r.top, r.bottom, c.top, c.bottom); }
      var sc = Math.max(0, main) + side * 3 + centre(r, c) * 0.01;
      if (sc < ws) { ws = sc; win = e; }
    }
    return win;
  }
  function gap(a0, a1, b0, b1) { return a1 < b0 ? b0 - a1 : (b1 < a0 ? a0 - b1 : 0); }
  function centre(r, c) { var dx = (r.left + r.right - c.left - c.right) / 2, dy = (r.top + r.bottom - c.top - c.bottom) / 2; return Math.sqrt(dx * dx + dy * dy); }

  function focusEl(e) {
    try { e.focus({ preventScroll: true }); } catch (x) { e.focus(); }
    if (e.scrollIntoViewIfNeeded) e.scrollIntoViewIfNeeded(false); else if (e.scrollIntoView) e.scrollIntoView(false);
  }
  function scroller(e) {
    for (var p = e; p && p !== document.body; p = p.parentNode) {
      if (p.nodeType === 1 && p.scrollHeight > p.clientHeight + 4) {
        var oy = window.getComputedStyle(p).overflowY;
        if (oy === 'auto' || oy === 'scroll') return p;
      }
    }
    return null;
  }
  function canScroll(p, dir) { return dir === 'd' ? p.scrollTop + p.clientHeight < p.scrollHeight - 2 : p.scrollTop > 0; }
  function navTab() { return document.querySelector('#nav .on') || document.querySelector('#nav button'); }

  function move(dir) {
    var cur = document.activeElement, root = layer();
    if (!cur || cur === document.body || !root.contains(cur) || !shown(cur)) {
      var first = root.id === 'boot' ? items(root)[0] : navTab();
      if (first) focusEl(first);
      return true;
    }
    // Sohbet kutusu: önce kaydır.
    if (scrollOnly(cur) && (dir === 'u' || dir === 'd') && canScroll(cur, dir)) { cur.scrollTop += dir === 'd' ? STEP : -STEP; return true; }
    var nx = best(cur, dir, items(root));
    if (nx) { focusEl(nx); return true; }
    // Yönde odaklanacak bir şey yoksa içinde bulunduğu sayfayı kaydır (uzun listelerin altını okumak için).
    var sp = scroller(cur);
    if (sp && (dir === 'u' || dir === 'd') && canScroll(sp, dir)) { sp.scrollTop += dir === 'd' ? STEP : -STEP; return true; }
    return true;
  }

  function exitApp() {
    try { if (window.PalmSystem && window.PalmSystem.platformBack) { window.PalmSystem.platformBack(); return; } } catch (e) {}
    try { window.close(); } catch (e) {}
  }
  function back() {
    var b = document.getElementById('boot');
    if (b && !b.hidden) return exitApp();
    var nav = document.getElementById('nav'), a = document.activeElement;
    if (typeof tab !== 'undefined' && tab !== 'chat' && typeof go === 'function') {
      if (nav && nav.contains(a)) { go('chat'); var c = nav.querySelector('[data-tab=chat]'); if (c) focusEl(c); return; }
      var t = navTab(); if (t) focusEl(t); return;
    }
    if (nav && !nav.contains(a)) { var t2 = navTab(); if (t2) return focusEl(t2); }
    exitApp();
  }

  document.addEventListener('keydown', function (e) {
    var k = e.keyCode;
    if (k === BACK) { e.preventDefault(); back(); return; }
    var dir = DIR[k];
    if (!dir || e.altKey || e.ctrlKey || e.metaKey) return;
    var t = e.target;
    if (t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA') && (dir === 'l' || dir === 'r')) {
      // İmleç kenarda değilse yazı içinde hareket etsin.
      var v = t.value || '', s = t.selectionStart, en = t.selectionEnd;
      if (s != null && ((dir === 'l' && !(s === 0 && en === 0)) || (dir === 'r' && !(s === v.length && en === v.length)))) return;
    }
    e.preventDefault();
    move(dir);
  }, true);

  // Liste yeniden çizilince (Modeller, API, Ayarlar, indirme çubuğu) odağı geri getir.
  var last = null, lastKey = '', lastBox = '', lastIdx = -1, pendingT = 0;
  function key(e) { return e.tagName + '|' + (e.getAttribute('data-i') || e.getAttribute('data-tab') || '') + '|' + (e.textContent || e.placeholder || '').replace(/\s+/g, ' ').trim(); }
  document.addEventListener('focusin', function (e) {
    var t = e.target; if (!t || t === document.body || t === document) return;
    var b = t.parentNode; while (b && b !== document && !b.id) b = b.parentNode;
    last = t; lastKey = key(t); lastBox = b && b.id ? b.id : ''; lastIdx = lastBox ? items(document.getElementById(lastBox)).indexOf(t) : -1;
    pendingT = 0;
  });
  function restore() {
    if (!last || document.body.contains(last)) return;
    var a = document.activeElement; if (a && a !== document.body) { last = null; return; }
    if (!pendingT) { pendingT = Date.now(); setTimeout(restore, 2100); }
    var box = lastBox && document.getElementById(lastBox), list = box ? items(box) : [];
    var pick = null;
    for (var i = 0; i < list.length && !pick; i++) if (key(list[i]) === lastKey) pick = list[i];
    if (!pick && list.length) pick = list[Math.max(0, Math.min(lastIdx, list.length - 1))];
    if (!pick && Date.now() - pendingT < 2000) return; // liste henüz çizilmedi, sonraki değişikliği bekle
    if (!pick) pick = navTab();
    last = null; pendingT = 0;
    if (pick) focusEl(pick);
  }
  if (window.MutationObserver) new MutationObserver(restore).observe(document.body, { childList: true, subtree: true });
  window.yerelNav = { move: move, back: back, best: best };
})();
