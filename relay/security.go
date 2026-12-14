package main

import (
	"crypto/subtle"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// adminToken korur: yalnızca uygulamanın kendisi (dosyayı okuyabilen ya da Luna servisinden alan)
// yönetim uç noktalarını çağırabilir. TV tarayıcısında açılan bir web sayfası bu değeri bilemez.
var adminToken string

func initAdminToken(path string) {
	adminToken = randHex(16)
	if path != "" {
		if err := os.WriteFile(path, []byte(adminToken), 0600); err != nil {
			log.Printf("admin token yazılamadı: %v", err)
		}
	}
}

func adminOK(r *http.Request) bool {
	t := r.Header.Get("X-Yerel-Admin")
	if t == "" {
		t = r.URL.Query().Get("a") // EventSource başlık gönderemez
	}
	return t != "" && subtle.ConstantTimeCompare([]byte(t), []byte(adminToken)) == 1
}

// appOrigin: webOS uygulaması file:// üzerinden açılır, tarayıcı Origin'i "null" ya da "file://" gönderir.
func appOrigin(o string) bool { return o == "null" || strings.HasPrefix(o, "file://") }

// browserFromWeb: isteği bir web sayfası mı yaptı (TV'deki tarayıcı gibi)?
func browserFromWeb(r *http.Request) bool {
	o := r.Header.Get("Origin")
	return o != "" && !appOrigin(o)
}

// cors: yönetim uç noktaları yalnızca uygulamanın kaynağına açılır; /v1 ve /e anahtarla korunduğu için herkese.
func cors(w http.ResponseWriter, r *http.Request) {
	o := r.Header.Get("Origin")
	public := strings.HasPrefix(r.URL.Path, "/v1/") || strings.HasPrefix(r.URL.Path, "/e/")
	switch {
	case public:
		w.Header().Set("Access-Control-Allow-Origin", "*")
	case appOrigin(o):
		w.Header().Set("Access-Control-Allow-Origin", o)
		w.Header().Set("Vary", "Origin")
	default:
		return
	}
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key, X-Yerel-Admin")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
}

// Telefon kodu için IP başına basit deneme sınırı.
var (
	failMu sync.Mutex
	fails  = map[string][]time.Time{}
)

func clientIP(r *http.Request) string {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	return h
}

func tooManyFails(ip string) bool {
	failMu.Lock()
	defer failMu.Unlock()
	keep := fails[ip][:0]
	for _, t := range fails[ip] {
		if time.Since(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	fails[ip] = keep
	return len(keep) >= 10
}

func noteFail(ip string) {
	failMu.Lock()
	fails[ip] = append(fails[ip], time.Now())
	if len(fails) > 1000 {
		fails = map[string][]time.Time{}
	}
	failMu.Unlock()
}
