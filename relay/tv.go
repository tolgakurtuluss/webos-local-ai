package main

// TV komutları: ses, uygulama/giriş açma, ekranı kapatıp açma. Relay root olarak çalıştığı için
// luna-send'i doğrudan çağırır; böylece YEREL arka plandayken de telefondan gelen komutlar çalışır.
// Yalnızca aşağıdaki sabit çağrılar yapılır, dışarıdan gelen metin hiçbir zaman Luna adresi olmaz.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

var lunaBin = "luna-send"

const (
	lAudio   = "luna://com.webos.service.audio/master/"
	lAudio2  = "luna://com.webos.audio/"
	lApps    = "luna://com.webos.applicationManager/"
	lPower   = "luna://com.webos.service.tvpower/power/"
	lInputs  = "luna://com.webos.service.eim/getAllInputStatus"
	lToast   = "luna://com.webos.notification/createToast"
	toastAs  = "com.webos.service.secondscreen.gateway"
	selfApp  = "com.tk.localai"
	tvTimout = 6 * time.Second
)

func init() {
	if _, err := os.Stat("/usr/bin/luna-send"); err == nil {
		lunaBin = "/usr/bin/luna-send"
	}
}

type lunaErr struct{ Text string }

func (e lunaErr) Error() string { return e.Text }

// luna: tek bir Luna çağrısı. asApp boş değilse çağrı o uygulama adına yapılır (bildirim için gerekli).
func luna(uri string, payload interface{}, asApp string) (map[string]interface{}, error) {
	b, _ := json.Marshal(payload)
	args := []string{"-n", "1"}
	if asApp != "" {
		args = append(args, "-a", asApp)
	}
	args = append(args, uri, string(b))
	ctx, cancel := context.WithTimeout(context.Background(), tvTimout)
	defer cancel()
	out, err := exec.CommandContext(ctx, lunaBin, args...).Output()
	if err != nil && len(out) == 0 {
		return nil, lunaErr{"luna-send: " + err.Error()}
	}
	var m map[string]interface{}
	if json.Unmarshal(out, &m) != nil {
		return nil, lunaErr{"luna-send: " + strings.TrimSpace(string(out))}
	}
	if rv, _ := m["returnValue"].(bool); !rv {
		t, _ := m["errorText"].(string)
		if t == "" {
			t = "returnValue false"
		}
		return m, lunaErr{t}
	}
	return m, nil
}

// lunaEither: önce ilk adresi, olmazsa ikinciyi dener (TV modelleri arasında farklılık var).
func lunaEither(a, b string, payload interface{}) (map[string]interface{}, error) {
	m, err := luna(a, payload, "")
	if err == nil {
		return m, nil
	}
	if m2, err2 := luna(b, payload, ""); err2 == nil {
		return m2, nil
	}
	return m, err
}

func num(v interface{}) (int, bool) {
	f, ok := v.(float64)
	return int(f), ok
}

func volState() (map[string]interface{}, error) {
	m, err := luna(lAudio+"getVolume", map[string]interface{}{}, "")
	if err != nil {
		return nil, err
	}
	st, _ := m["volumeStatus"].(map[string]interface{})
	if st == nil {
		st = m
	}
	res := map[string]interface{}{}
	if v, ok := num(st["volume"]); ok {
		res["volume"] = v
	}
	if mu, ok := st["muteStatus"].(bool); ok {
		res["muted"] = mu
	}
	return res, nil
}

// ---- uygulama ve giriş adlarını çözme ----

type tvTarget struct {
	ID, Title string
	keys      []string
}

var (
	tgtMu   sync.Mutex
	tgtList []tvTarget
	tgtAt   time.Time
)

// Uygulama adının yanında kullanılabilecek genel adlar (uygulama TV'de yüklüyse geçerli).
var tvAliases = map[string]string{
	"ayarlar": "com.palm.app.settings", "settings": "com.palm.app.settings", "einstellungen": "com.palm.app.settings",
	"parametres": "com.palm.app.settings", "reglages": "com.palm.app.settings", "ajustes": "com.palm.app.settings", "configuracion": "com.palm.app.settings",
	"tarayici": "com.webos.app.browser", "internet": "com.webos.app.browser", "browser": "com.webos.app.browser",
	"navigateur": "com.webos.app.browser", "navegador": "com.webos.app.browser",
	"tv": "com.webos.app.livetv", "televizyon": "com.webos.app.livetv", "canlitv": "com.webos.app.livetv", "livetv": "com.webos.app.livetv",
	"fernsehen": "com.webos.app.livetv", "television": "com.webos.app.livetv", "tele": "com.webos.app.livetv",
	"youtube": "youtube.leanback.v4",
}

var foldMap = map[rune]string{'ı': "i", 'ş': "s", 'ğ': "g", 'ü': "u", 'ö': "o", 'ç': "c", 'â': "a", 'î': "i", 'û': "u",
	'é': "e", 'è': "e", 'ê': "e", 'ë': "e", 'à': "a", 'ä': "a", 'á': "a", 'í': "i", 'ó': "o", 'ú': "u", 'ñ': "n", 'ß': "ss", 'œ': "oe"}

// fold: küçük harf, aksansız, yalnızca harf ve rakam.
func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.ReplaceAll(s, "İ", "i")) {
		if f, ok := foldMap[r]; ok {
			b.WriteString(f)
		} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func loadTargets() []tvTarget {
	tgtMu.Lock()
	defer tgtMu.Unlock()
	if tgtList != nil && time.Since(tgtAt) < time.Minute {
		return tgtList
	}
	var list []tvTarget
	have := map[string]bool{}
	// girişler önce: "PS5", "HDMI 2" gibi adlar uygulamalardan önce eşleşsin
	if m, err := luna(lInputs, map[string]interface{}{}, ""); err == nil {
		ds, _ := m["devices"].([]interface{})
		for _, d := range ds {
			dv, _ := d.(map[string]interface{})
			app, _ := dv["appId"].(string)
			if app == "" {
				continue
			}
			lbl, _ := dv["label"].(string)
			id, _ := dv["id"].(string)
			t := tvTarget{ID: app, Title: lbl, keys: []string{fold(lbl), fold(id)}}
			if p, ok := num(dv["port"]); ok && strings.HasPrefix(strings.ToUpper(id), "HDMI") {
				t.keys = append(t.keys, fold("hdmi"+string(rune('0'+p))))
			}
			list = append(list, t)
			have[app] = true
		}
	}
	if m, err := luna(lApps+"listApps", map[string]interface{}{}, ""); err == nil {
		as, _ := m["apps"].([]interface{})
		for _, a := range as {
			av, _ := a.(map[string]interface{})
			id, _ := av["id"].(string)
			title, _ := av["title"].(string)
			if id == "" || have[id] {
				continue
			}
			have[id] = true
			if vis, ok := av["visible"].(bool); ok && !vis {
				// gizli sistem uygulamaları yalnızca genel adlarla açılabilir
				list = append(list, tvTarget{ID: id, Title: title})
				continue
			}
			list = append(list, tvTarget{ID: id, Title: title, keys: []string{fold(title)}})
		}
	}
	if len(list) > 0 {
		tgtList, tgtAt = list, time.Now()
	}
	return list
}

// resolveTarget: kullanıcının yazdığı adı bir uygulamaya ya da girişe eşler; bulamazsa boş döner.
func resolveTarget(name string, list []tvTarget) (tvTarget, bool) {
	q := fold(name)
	if q == "" {
		return tvTarget{}, false
	}
	byID := map[string]tvTarget{}
	for _, t := range list {
		byID[t.ID] = t
	}
	// 1) tam eşleşme
	for _, t := range list {
		for _, k := range t.keys {
			if k != "" && k == q {
				return t, true
			}
		}
	}
	if id, ok := tvAliases[q]; ok {
		if t, ok := byID[id]; ok {
			return t, true
		}
	}
	// 2) ekli hâl: "netflixi", "youtubeu", "ps5e" (ad + en fazla 3 harf)
	for _, t := range list {
		for _, k := range t.keys {
			if len(k) >= 2 && strings.HasPrefix(q, k) && len(q)-len(k) <= 3 {
				return t, true
			}
		}
	}
	for a, id := range tvAliases {
		if strings.HasPrefix(q, a) && len(q)-len(a) <= 3 && len(a) >= 4 {
			if t, ok := byID[id]; ok {
				return t, true
			}
		}
	}
	// 3) adın başı: "prime" → "Prime Video"
	if len(q) >= 3 {
		for _, t := range list {
			for _, k := range t.keys {
				if strings.HasPrefix(k, q) {
					return t, true
				}
			}
		}
	}
	return tvTarget{}, false
}

// ---- komutlar ----

type tvReq struct {
	Cmd string `json:"cmd"`
	Arg string `json:"arg"`
	N   int    `json:"n"`
}

var errNotFound = errors.New("not_found")

// tvRun: izin verilen komutu çalıştırır, sonucu döner.
func tvRun(q tvReq) (map[string]interface{}, error) {
	e := map[string]interface{}{}
	switch q.Cmd {
	case "volume":
		return volState()
	case "vol_up", "vol_down":
		m := "volumeUp"
		if q.Cmd == "vol_down" {
			m = "volumeDown"
		}
		if _, err := lunaEither(lAudio+m, lAudio2+m, e); err != nil {
			return nil, err
		}
		return volState()
	case "vol_set":
		n := q.N
		if n < 0 {
			n = 0
		}
		if n > 100 {
			n = 100
		}
		if _, err := lunaEither(lAudio+"setVolume", lAudio2+"setVolume", map[string]interface{}{"volume": n}); err != nil {
			return nil, err
		}
		return volState()
	case "mute", "unmute":
		on := q.Cmd == "mute"
		if _, err := lunaEither(lAudio2+"setMute", lAudio+"muteVolume", map[string]interface{}{"mute": on}); err != nil {
			return nil, err
		}
		if st, err := volState(); err == nil {
			return st, nil
		}
		return map[string]interface{}{"muted": on}, nil
	case "screen_off", "screen_on":
		m := "turnOffScreen"
		if q.Cmd == "screen_on" {
			m = "turnOnScreen"
		}
		r, err := luna(lPower+m, e, "")
		if err != nil {
			return nil, err
		}
		st, _ := r["state"].(string)
		return map[string]interface{}{"state": st}, nil
	case "open":
		t, ok := resolveTarget(q.Arg, loadTargets())
		if !ok {
			return nil, errNotFound
		}
		if _, err := luna(lApps+"launch", map[string]interface{}{"id": t.ID}, ""); err != nil {
			return nil, err
		}
		return map[string]interface{}{"id": t.ID, "title": t.Title}, nil
	}
	return nil, errors.New("bad_cmd")
}

func tvToast(text string) {
	if r := []rune(strings.TrimSpace(text)); len(r) > 0 {
		if len(r) > 120 {
			r = append(r[:119], '…')
		}
		luna(lToast, map[string]interface{}{"message": string(r)}, toastAs)
	}
}

// selfForeground: YEREL ekranda mı? (bilinmiyorsa evet sayılır, gereksiz bildirim çıkmasın)
func selfForeground() bool {
	m, err := luna(lApps+"getForegroundAppInfo", map[string]interface{}{}, "")
	if err != nil {
		return true
	}
	id, _ := m["appId"].(string)
	return id == selfApp
}

func tvResult(w http.ResponseWriter, res map[string]interface{}, err error) {
	switch {
	case err == nil:
		writeJSON(w, map[string]interface{}{"ok": true, "res": res})
	case err == errNotFound:
		writeJSON(w, map[string]interface{}{"ok": false, "code": "not_found"})
	case err.Error() == "bad_cmd":
		jerr(w, 400, "bad_cmd")
	default:
		writeJSON(w, map[string]interface{}{"ok": false, "code": "failed", "detail": err.Error()})
	}
}

// tvAPI: TV'deki uygulamanın komut çağrısı (yalnızca yerel ve yönetici anahtarıyla).
func tvAPI(w http.ResponseWriter, r *http.Request) {
	var q tvReq
	if !readBody(w, r, &q) {
		return
	}
	if getCfg().TVCmdsOff {
		writeJSON(w, map[string]interface{}{"ok": false, "code": "off"})
		return
	}
	res, err := tvRun(q)
	tvResult(w, res, err)
}

// ---- telefondan komut ----
// 1) /api/phone/tv: komut çalışır, kullanıcının mesajı sohbete eklenir, yanıt için bir numara döner.
// 2) /api/phone/tv/done: telefon sonucu kendi dilinde yazar; relay bunu sohbete ekler, TV'ye iletir
//    ve YEREL ekranda değilse TV'de bildirim olarak gösterir.

type pendCmd struct {
	cmd  string
	user pmsg
	text string
	at   time.Time
	ok   bool
}

var (
	pendMu sync.Mutex
	pend   = map[string]pendCmd{}
)

func phoneTokOK(w http.ResponseWriter, r *http.Request, t string) bool {
	ip := clientIP(r)
	if tooManyFails(ip) {
		http.Error(w, "slow down", 429)
		return false
	}
	mu.Lock()
	ok := t != "" && t == token
	mu.Unlock()
	if !ok {
		noteFail(ip)
		time.Sleep(400 * time.Millisecond)
		http.Error(w, "token", 403)
	}
	return ok
}

func phoneTV(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var b struct {
		T    string `json:"t"`
		Text string `json:"text"`
		tvReq
	}
	if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&b) != nil {
		http.Error(w, "bad", 400)
		return
	}
	if !phoneTokOK(w, r, b.T) {
		return
	}
	txt := strings.TrimSpace(b.Text)
	if txt == "" || utf8.RuneCountInString(txt) > 500 {
		http.Error(w, "text", 400)
		return
	}
	var res map[string]interface{}
	var err error
	if getCfg().PhoneCmdsOff || getCfg().TVCmdsOff {
		err = errors.New("phone_off")
	} else if res, err = tvRun(b.tvReq); err == errNotFound {
		// ad bulunamadı: telefon bunu normal mesaj olarak gönderir
		writeJSON(w, map[string]interface{}{"ok": false, "code": "not_found"})
		return
	} else if err != nil && err.Error() == "bad_cmd" {
		jerr(w, 400, "bad_cmd")
		return
	}
	u := phoneAddUser(txt, "phone")
	key := randHex(8)
	pendMu.Lock()
	for k, p := range pend {
		if time.Since(p.at) > time.Minute {
			delete(pend, k)
		}
	}
	pend[key] = pendCmd{cmd: b.Cmd, user: u, text: txt, at: time.Now(), ok: err == nil}
	pendMu.Unlock()
	out := map[string]interface{}{"ok": err == nil, "res": res, "key": key}
	if err != nil {
		if err.Error() == "phone_off" {
			out["code"] = "phone_off"
		} else {
			out["code"], out["detail"] = "failed", err.Error()
		}
	}
	writeJSON(w, out)
}

func phoneTVDone(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var b struct {
		T     string `json:"t"`
		Key   string `json:"key"`
		Reply string `json:"reply"`
	}
	if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&b) != nil {
		http.Error(w, "bad", 400)
		return
	}
	if !phoneTokOK(w, r, b.T) {
		return
	}
	pendMu.Lock()
	p, ok := pend[b.Key]
	delete(pend, b.Key)
	pendMu.Unlock()
	if !ok {
		http.Error(w, "key", 404)
		return
	}
	reply := strings.TrimSpace(b.Reply)
	if rr := []rune(reply); len(rr) > 300 {
		reply = string(rr[:300])
	}
	pmu.Lock()
	bot := pupsert(pmsg{Role: "bot", Text: reply, Done: true, Err: !p.ok})
	pmu.Unlock()
	msg, _ := json.Marshal(map[string]interface{}{"type": "cmd", "cmd": p.cmd, "from": "phone", "text": p.text, "reply": reply, "err": !p.ok, "uid": p.user.ID, "bid": bot.ID})
	mu.Lock()
	for ch := range subs {
		select {
		case ch <- string(msg):
		default:
		}
	}
	mu.Unlock()
	if p.ok && reply != "" && p.cmd != "screen_off" {
		go func() {
			if !selfForeground() {
				tvToast("YEREL · " + reply)
			}
		}()
	}
	writeJSON(w, map[string]interface{}{"ok": true, "id": bot.ID})
}
