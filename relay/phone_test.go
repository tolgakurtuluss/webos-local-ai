package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func phoneReset() {
	pmu.Lock()
	plog, pseq, psubs = nil, 0, map[chan string]bool{}
	pmu.Unlock()
	failMu.Lock()
	fails = map[string][]time.Time{}
	failMu.Unlock()
}

func push(t *testing.T, body string) pmsg {
	t.Helper()
	w := httptest.NewRecorder()
	chatPush(w, httptest.NewRequest("POST", "/api/chat/push", strings.NewReader(body)))
	if w.Code != 200 {
		t.Fatalf("push %s: %d %s", body, w.Code, w.Body.String())
	}
	var m pmsg
	json.Unmarshal(w.Body.Bytes(), &m)
	return m
}

func TestChatPushUpsert(t *testing.T) {
	phoneReset()
	u := push(t, `{"type":"user","text":"selam","from":"tv"}`)
	b := push(t, `{"type":"bot","text":"Mer"}`)
	if u.ID == b.ID || b.ID == 0 {
		t.Fatalf("ids: %d %d", u.ID, b.ID)
	}
	b2 := push(t, `{"type":"bot","id":`+itoa(b.ID)+`,"text":"Merhaba","done":true}`)
	if b2.ID != b.ID {
		t.Fatal("same reply must keep its id")
	}
	if len(plog) != 2 || plog[1].Text != "Merhaba" || !plog[1].Done {
		t.Fatalf("log: %+v", plog)
	}
	// Bilinmeyen id yeni mesaj olur, kullanıcı mesajının üstüne yazmaz.
	b3 := push(t, `{"type":"bot","id":`+itoa(u.ID)+`,"text":"x"}`)
	if b3.ID == u.ID || plog[0].Text != "selam" {
		t.Fatal("bot push must not overwrite a user message")
	}
	push(t, `{"type":"clear"}`)
	if len(plog) != 0 {
		t.Fatal("clear")
	}
}

func TestChatPushKeepsLast(t *testing.T) {
	phoneReset()
	for i := 0; i < phoneKeep+10; i++ {
		push(t, `{"type":"user","text":"m"}`)
	}
	if len(plog) != phoneKeep {
		t.Fatalf("kept %d", len(plog))
	}
	w := httptest.NewRecorder()
	chatPush(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"type":"nope"}`)))
	if w.Code != 400 {
		t.Fatal("unknown type must be 400")
	}
}

func TestPhoneEventsToken(t *testing.T) {
	phoneReset()
	mu.Lock()
	token = "abcd"
	mu.Unlock()
	srv := httptest.NewServer(http.HandlerFunc(phoneEvents))
	defer srv.Close()
	r, err := http.Get(srv.URL + "?t=wrong")
	if err != nil || r.StatusCode != 403 {
		t.Fatalf("wrong token: %v %v", err, r)
	}
	r.Body.Close()

	phoneAddUser("ilk", "phone")
	r, err = http.Get(srv.URL + "?t=abcd")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("good token: %v %v", err, r)
	}
	defer r.Body.Close()
	rd := bufio.NewReader(r.Body)
	next := func() map[string]interface{} {
		for {
			l, err := rd.ReadString('\n')
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(l, "data: ") {
				var v map[string]interface{}
				json.Unmarshal([]byte(l[6:]), &v)
				return v
			}
		}
	}
	if s := next(); s["type"] != "snap" || len(s["msgs"].([]interface{})) != 1 {
		t.Fatalf("snap: %v", s)
	}
	push(t, `{"type":"bot","text":"yanıt","done":true}`)
	if m := next(); m["type"] != "msg" || m["msg"].(map[string]interface{})["text"] != "yanıt" {
		t.Fatalf("msg: %v", m)
	}
	phoneKick()
	if m := next(); m["type"] != "bye" {
		t.Fatalf("bye: %v", m)
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }
