package main

// Telefonda tam sohbet: yanıtı yine TV'deki uygulama üretir (tek model, ek RAM yok),
// relay sohbetin son mesajlarını tutar ve telefonlara canlı olarak iletir.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type pmsg struct {
	ID   int    `json:"id"`
	Role string `json:"role"` // user | bot
	From string `json:"from,omitempty"`
	Text string `json:"text"`
	Done bool   `json:"done"`
	Err  bool   `json:"err,omitempty"`
}

const (
	phoneKeep    = 40   // telefonda gösterilen son mesaj sayısı
	phoneMaxText = 8000 // bir mesajın en fazla uzunluğu (rune)
	phoneMaxSubs = 8    // aynı anda bağlı telefon sayısı
)

var (
	pmu   sync.Mutex
	pseq  int
	plog  []pmsg
	psubs = map[chan string]bool{}
)

func clip(s string) string {
	if utf8.RuneCountInString(s) <= phoneMaxText {
		return s
	}
	r := []rune(s)
	return string(r[:phoneMaxText])
}

// pbroadcast: pmu tutulurken çağrılır.
func pbroadcast(v interface{}) {
	b, _ := json.Marshal(v)
	for ch := range psubs {
		select {
		case ch <- string(b):
		default:
		}
	}
}

// pupsert: pmu tutulurken çağrılır.
func pupsert(m pmsg) pmsg {
	for i := range plog {
		if plog[i].ID == m.ID {
			plog[i] = m
			pbroadcast(map[string]interface{}{"type": "msg", "msg": m})
			return m
		}
	}
	if m.ID == 0 {
		pseq++
		m.ID = pseq
	}
	plog = append(plog, m)
	if len(plog) > phoneKeep {
		plog = append([]pmsg(nil), plog[len(plog)-phoneKeep:]...)
	}
	pbroadcast(map[string]interface{}{"type": "msg", "msg": m})
	return m
}

func phoneAddUser(text, from string) pmsg {
	pmu.Lock()
	defer pmu.Unlock()
	return pupsert(pmsg{Role: "user", From: from, Text: clip(text), Done: true})
}

// phoneClear: yeni sohbet ya da kod yenilendiğinde.
func phoneClear() {
	pmu.Lock()
	plog = nil
	pbroadcast(map[string]string{"type": "clear"})
	pmu.Unlock()
}

// phoneKick: QR kodu yenilenince eski kodla bağlı telefonların bağlantısını keser.
func phoneKick() {
	pmu.Lock()
	pbroadcast(map[string]string{"type": "bye"})
	pmu.Unlock()
}

// chatPush: TV uygulaması (yönetim jetonuyla) sohbetteki değişiklikleri bildirir.
//
//	{"type":"user","text":"...","from":"tv"}            -> yeni kullanıcı mesajı
//	{"type":"bot","id":0,"text":"...","done":false}    -> yeni (id 0) ya da süren yanıt
//	{"type":"clear"}                                    -> yeni sohbet
//	{"type":"sync","msgs":[{"role":"user","text":".."}]} -> açılışta TV'deki geçmiş
func chatPush(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Type string `json:"type"`
		ID   int    `json:"id"`
		Text string `json:"text"`
		From string `json:"from"`
		Done bool   `json:"done"`
		Err  bool   `json:"err"`
		Msgs []pmsg `json:"msgs"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 256*1024)
	if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&b) != nil {
		jerr(w, 400, "bad_req")
		return
	}
	pmu.Lock()
	defer pmu.Unlock()
	switch b.Type {
	case "user":
		from := b.From
		if from != "phone" {
			from = "tv"
		}
		writeJSON(w, pupsert(pmsg{Role: "user", From: from, Text: clip(b.Text), Done: true}))
	case "bot":
		if b.ID != 0 {
			found := false
			for _, m := range plog {
				if m.ID == b.ID && m.Role == "bot" {
					found = true
				}
			}
			if !found {
				b.ID = 0
			}
		}
		writeJSON(w, pupsert(pmsg{ID: b.ID, Role: "bot", Text: clip(b.Text), Done: b.Done, Err: b.Err}))
	case "clear":
		plog = nil
		pbroadcast(map[string]string{"type": "clear"})
		writeJSON(w, map[string]bool{"ok": true})
	case "sync":
		plog = nil
		ms := b.Msgs
		if len(ms) > phoneKeep {
			ms = ms[len(ms)-phoneKeep:]
		}
		for _, m := range ms {
			if m.Role != "user" && m.Role != "bot" {
				continue
			}
			pseq++
			plog = append(plog, pmsg{ID: pseq, Role: m.Role, From: m.From, Text: clip(m.Text), Done: true, Err: m.Err})
		}
		pbroadcast(map[string]interface{}{"type": "snap", "msgs": plog})
		writeJSON(w, map[string]bool{"ok": true})
	default:
		jerr(w, 400, "bad_req")
	}
}

// phoneEvents: telefonun canlı akışı. İlk olay geçmişin tamamı (snap), sonra değişiklikler.
func phoneEvents(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		return
	}
	ip := clientIP(r)
	if tooManyFails(ip) {
		http.Error(w, "slow down", 429)
		return
	}
	mu.Lock()
	good := r.URL.Query().Get("t") == token
	mu.Unlock()
	if !good {
		noteFail(ip)
		time.Sleep(400 * time.Millisecond)
		http.Error(w, "token", 403)
		return
	}
	ch := make(chan string, 64)
	pmu.Lock()
	if len(psubs) >= phoneMaxSubs {
		pmu.Unlock()
		http.Error(w, "busy", 503)
		return
	}
	psubs[ch] = true
	snap, _ := json.Marshal(map[string]interface{}{"type": "snap", "msgs": append([]pmsg{}, plog...)})
	pmu.Unlock()
	defer func() { pmu.Lock(); delete(psubs, ch); pmu.Unlock() }()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	fmt.Fprintf(w, "data: %s\n\n", snap)
	f.Flush()
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case m := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", m)
			f.Flush()
			if strings.Contains(m, `"type":"bye"`) {
				return
			}
		case <-t.C:
			mu.Lock()
			still := r.URL.Query().Get("t") == token
			mu.Unlock()
			if !still {
				fmt.Fprint(w, "data: {\"type\":\"bye\"}\n\n")
				f.Flush()
				return
			}
			fmt.Fprint(w, ": ka\n\n")
			f.Flush()
		case <-r.Context().Done():
			return
		}
	}
}
