package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Sahte luna-send: çağrıları kaydeder, TV'de görülen yanıtları döner.
const fakeLuna = `#!/bin/sh
for a; do uri_prev="$uri"; uri="$a"; done
echo "$*" >> "$LOGF"
case "$uri_prev" in
*master/getVolume) echo '{"volumeStatus":{"volume":6,"muteStatus":false},"returnValue":true}' ;;
*master/volumeUp|*master/volumeDown) echo '{"volume":6,"returnValue":true}' ;;
*master/setVolume) echo '{"returnValue":false,"errorText":"Unknown method"}' ;;
*com.webos.audio/setVolume|*com.webos.audio/setMute) echo '{"returnValue":true}' ;;
*getAllInputStatus) echo '{"devices":[{"id":"HDMI_1","port":1,"appId":"com.webos.app.hdmi1","label":"PS5"},{"id":"HDMI_2","port":2,"appId":"com.webos.app.hdmi2","label":"HDMI 2"}],"returnValue":true}' ;;
*listApps) echo '{"apps":[{"id":"youtube.leanback.v4","title":"YouTube","visible":true},{"id":"netflix","title":"Netflix","visible":true},{"id":"com.palm.app.settings","title":"Settings","visible":false},{"id":"com.webos.app.hdmi1","title":"HDMI1","visible":false}],"returnValue":true}' ;;
*applicationManager/launch) echo '{"returnValue":true}' ;;
*getForegroundAppInfo) echo '{"appId":"youtube.leanback.v4","returnValue":true}' ;;
*createToast) echo '{"toastId":"x","returnValue":true}' ;;
*turnOffScreen) echo '{"state":"Screen Off","returnValue":true}' ;;
*turnOnScreen) echo '{"state":"Active","returnValue":true}' ;;
*) echo '{"returnValue":false,"errorText":"unknown"}' ;;
esac
`

func setupLuna(t *testing.T) string {
	d := t.TempDir()
	bin := filepath.Join(d, "luna-send")
	os.WriteFile(bin, []byte(fakeLuna), 0755)
	logf := filepath.Join(d, "calls")
	t.Setenv("LOGF", logf)
	old := lunaBin
	lunaBin = bin
	t.Cleanup(func() { lunaBin = old })
	tgtMu.Lock()
	tgtList = nil
	tgtMu.Unlock()
	cfgMu.Lock()
	cfg.TVCmdsOff, cfg.PhoneCmdsOff = false, false
	cfgMu.Unlock()
	return logf
}

func calls(f string) string { b, _ := os.ReadFile(f); return string(b) }

func TestTVRun(t *testing.T) {
	logf := setupLuna(t)
	res, err := tvRun(tvReq{Cmd: "vol_up"})
	if err != nil || res["volume"] != 6 {
		t.Fatalf("vol_up %v %v", res, err)
	}
	// setVolume: ilk adres başarısız, ikincisine geçmeli
	if _, err := tvRun(tvReq{Cmd: "vol_set", N: 250}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(calls(logf), `com.webos.audio/setVolume {"volume":100}`) {
		t.Fatalf("setVolume fallback / clamp missing:\n%s", calls(logf))
	}
	if r, err := tvRun(tvReq{Cmd: "screen_off"}); err != nil || r["state"] != "Screen Off" {
		t.Fatalf("screen_off %v %v", r, err)
	}
	for in, want := range map[string]string{"youtube": "youtube.leanback.v4", "YouTube'u": "youtube.leanback.v4", "netflixi": "netflix",
		"ps5": "com.webos.app.hdmi1", "hdmi 2": "com.webos.app.hdmi2", "HDMI2": "com.webos.app.hdmi2", "ayarlar": "com.palm.app.settings", "net": "netflix"} {
		r, err := tvRun(tvReq{Cmd: "open", Arg: in})
		if err != nil || r["id"] != want {
			t.Errorf("open %q: %v %v, want %s", in, r, err, want)
		}
	}
	for _, in := range []string{"kapiyi", "bunu", "x"} {
		if _, err := tvRun(tvReq{Cmd: "open", Arg: in}); err != errNotFound {
			t.Errorf("open %q should be not found, got %v", in, err)
		}
	}
	if _, err := tvRun(tvReq{Cmd: "rm -rf"}); err == nil {
		t.Fatal("unknown command accepted")
	}
	if strings.Contains(calls(logf), "rm") {
		t.Fatal("unknown command reached luna-send")
	}
}

func post(t *testing.T, h http.HandlerFunc, path string, body interface{}) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	r := httptest.NewRequest("POST", path, bytes.NewReader(b))
	r.RemoteAddr = "192.168.1.50:1234"
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

func TestPhoneTV(t *testing.T) {
	logf := setupLuna(t)
	newToken()
	mu.Lock()
	tk := token
	ch := make(chan string, 4)
	subs[ch] = true
	mu.Unlock()
	defer func() { mu.Lock(); delete(subs, ch); mu.Unlock() }()

	if w := post(t, phoneTV, "/api/phone/tv", map[string]interface{}{"t": "bad", "text": "sesi kıs", "cmd": "vol_down"}); w.Code != 403 {
		t.Fatalf("wrong token: %d", w.Code)
	}
	w := post(t, phoneTV, "/api/phone/tv", map[string]interface{}{"t": tk, "text": "kapıyı aç", "cmd": "open", "arg": "kapiyi"})
	var j map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &j)
	if j["code"] != "not_found" || j["key"] != nil {
		t.Fatalf("not_found: %s", w.Body)
	}
	w = post(t, phoneTV, "/api/phone/tv", map[string]interface{}{"t": tk, "text": "sesi kıs", "cmd": "vol_down"})
	json.Unmarshal(w.Body.Bytes(), &j)
	key, _ := j["key"].(string)
	if j["ok"] != true || key == "" {
		t.Fatalf("vol_down: %s", w.Body)
	}
	if w := post(t, phoneTVDone, "/api/phone/tv/done", map[string]interface{}{"t": tk, "key": key, "reply": "Ses 6."}); w.Code != 200 {
		t.Fatalf("done: %d %s", w.Code, w.Body)
	}
	if w := post(t, phoneTVDone, "/api/phone/tv/done", map[string]interface{}{"t": tk, "key": key, "reply": "again"}); w.Code != 404 {
		t.Fatalf("key reused: %d", w.Code)
	}
	select {
	case m := <-ch:
		if !strings.Contains(m, `"type":"cmd"`) || !strings.Contains(m, "Ses 6.") || !strings.Contains(m, "vol_down") {
			t.Fatalf("tv event: %s", m)
		}
	case <-time.After(time.Second):
		t.Fatal("no tv event")
	}
	pmu.Lock()
	last := plog[len(plog)-2:]
	pmu.Unlock()
	if last[0].Text != "sesi kıs" || last[1].Text != "Ses 6." || last[1].Role != "bot" {
		t.Fatalf("phone log: %+v", last)
	}
	// YEREL ekranda değil (sahte TV'de YouTube açık): bildirim gösterilmeli
	for i := 0; i < 40 && !strings.Contains(calls(logf), "createToast"); i++ {
		time.Sleep(50 * time.Millisecond)
	}
	if !strings.Contains(calls(logf), "-a com.webos.service.secondscreen.gateway luna://com.webos.notification/createToast") {
		t.Fatalf("toast missing:\n%s", calls(logf))
	}
	// telefondan komutlar kapalı
	cfgMu.Lock()
	cfg.PhoneCmdsOff = true
	cfgMu.Unlock()
	n := strings.Count(calls(logf), "volumeDown")
	w = post(t, phoneTV, "/api/phone/tv", map[string]interface{}{"t": tk, "text": "sesi kıs", "cmd": "vol_down"})
	json.Unmarshal(w.Body.Bytes(), &j)
	if j["code"] != "phone_off" || strings.Count(calls(logf), "volumeDown") != n {
		t.Fatalf("phone_off: %s", w.Body)
	}
}
