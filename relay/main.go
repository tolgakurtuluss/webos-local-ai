package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

var (
	mu       sync.Mutex
	token    string
	subs     = map[chan string]bool{}
	lastPing time.Time
	port     string
)

func newToken() {
	b := make([]byte, 8)
	rand.Read(b)
	mu.Lock()
	token = hex.EncodeToString(b)
	mu.Unlock()
}

func local(r *http.Request) bool {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func lanIP() string {
	if c, err := net.Dial("udp", "8.8.8.8:80"); err == nil {
		defer c.Close()
		return c.LocalAddr().(*net.UDPAddr).IP.String()
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil {
			return n.IP.String()
		}
	}
	return "127.0.0.1"
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func jerr(w http.ResponseWriter, status int, key string, detail ...string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	d := ""
	if len(detail) > 0 {
		d = detail[0]
	}
	json.NewEncoder(w).Encode(map[string]string{"error": key, "detail": d})
}

func info() map[string]interface{} {
	ip := lanIP()
	mu.Lock()
	defer mu.Unlock()
	return map[string]interface{}{
		"url":   fmt.Sprintf("http://%s:%s/m?t=%s", ip, port, token),
		"host":  ip + ":" + port,
		"phone": time.Since(lastPing) < 12*time.Second,
	}
}

func events(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	ch := make(chan string, 16)
	mu.Lock()
	subs[ch] = true
	mu.Unlock()
	defer func() { mu.Lock(); delete(subs, ch); mu.Unlock() }()
	fmt.Fprint(w, ": ok\n\n")
	f.Flush()
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case m := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", m)
			f.Flush()
		case <-t.C:
			fmt.Fprint(w, ": ka\n\n")
			f.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func ping(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	ok := r.URL.Query().Get("t") == token
	if ok {
		lastPing = time.Now()
	}
	tv := len(subs) > 0
	mu.Unlock()
	writeJSON(w, map[string]bool{"ok": ok, "tv": tv})
}

func send(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method", 405)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var b struct {
		T    string `json:"t"`
		Text string `json:"text"`
	}
	if json.NewDecoder(r.Body).Decode(&b) != nil {
		http.Error(w, "bad", 400)
		return
	}
	txt := strings.TrimSpace(b.Text)
	ip := clientIP(r)
	if tooManyFails(ip) {
		http.Error(w, "slow down", 429)
		return
	}
	mu.Lock()
	ok := b.T == token
	n := len(subs)
	mu.Unlock()
	if !ok {
		noteFail(ip)
		time.Sleep(400 * time.Millisecond)
		http.Error(w, "token", 403)
		return
	}
	if txt == "" || utf8.RuneCountInString(txt) > 500 {
		http.Error(w, "text", 400)
		return
	}
	if n == 0 {
		http.Error(w, "tv", 503)
		return
	}
	pm := phoneAddUser(txt, "phone")
	msg, _ := json.Marshal(map[string]interface{}{"text": txt, "from": "phone", "id": pm.ID})
	mu.Lock()
	for ch := range subs {
		select {
		case ch <- string(msg):
		default:
		}
	}
	mu.Unlock()
	writeJSON(w, map[string]interface{}{"ok": true, "id": pm.ID})
}

func readBody(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	if r.Method != "POST" || json.NewDecoder(r.Body).Decode(v) != nil {
		jerr(w, 400, "bad_req")
		return false
	}
	return true
}

func tailLog(n int) []string {
	b, err := os.ReadFile(filepath.Join(dataDir, "server.log"))
	if err != nil {
		return []string{}
	}
	if len(b) > 8192 {
		b = b[len(b)-8192:]
	}
	ls := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return ls
}

func routes(mux *http.ServeMux, only func(http.Handler) http.Handler, proxy http.Handler, ui string) {
	h := func(f http.HandlerFunc) http.Handler { return only(f) }
	mux.Handle("/v1/", apiGuard(proxy))
	mux.Handle("/e/", apiGuard(http.HandlerFunc(epHandler)))
	mux.Handle("/api/api", h(apiMgmt))
	mux.Handle("/api/api/", h(apiMgmt))
	mux.HandleFunc("/api/version", func(w http.ResponseWriter, r *http.Request) {
		if !local(r) {
			http.Error(w, "forbidden", 403)
			return
		}
		writeJSON(w, map[string]string{"version": version})
	})
	mux.Handle("/health", only(proxy))
	mux.Handle("/api/info", h(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, info()) }))
	mux.Handle("/api/rotate", h(func(w http.ResponseWriter, r *http.Request) { newToken(); phoneKick(); writeJSON(w, info()) }))
	mux.Handle("/api/events", h(events))
	mux.HandleFunc("/api/ping", ping)
	mux.HandleFunc("/api/send", send)
	mux.HandleFunc("/api/phone/events", phoneEvents)
	mux.Handle("/api/chat/push", h(chatPush))
	mux.Handle("/api/tv", h(tvAPI))
	mux.HandleFunc("/api/phone/tv", phoneTV)
	mux.HandleFunc("/api/phone/tv/done", phoneTVDone)
	mux.HandleFunc("/tvcmd.js", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, filepath.Join(ui, "tvcmd.js")) })
	mux.HandleFunc("/m", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, filepath.Join(ui, "m.html")) })
	mux.Handle("/fonts/", http.StripPrefix("/fonts/", http.FileServer(http.Dir(filepath.Join(ui, "fonts")))))

	mux.Handle("/api/diag", h(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]interface{}{"samples": lastSamples(60), "dev": device(), "server": serverStatus()})
	}))
	mux.Handle("/api/sys", h(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, device()) }))
	mux.Handle("/api/config", h(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			c := getCfg()
			keep := c.ModelDir
			if !readBody(w, r, &c) {
				return
			}
			c.ModelDir = keep
			setCfg(c)
			if r.URL.Query().Get("restart") == "1" {
				if err := llmStart(); err != nil {
					ej(w, 500, err)
					return
				}
			}
		}
		writeJSON(w, getCfg())
	}))
	mux.Handle("/api/server", h(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, serverStatus()) }))
	mux.Handle("/api/server/start", h(func(w http.ResponseWriter, r *http.Request) {
		if err := llmStart(); err != nil {
			ej(w, 500, err)
			return
		}
		writeJSON(w, serverStatus())
	}))
	mux.Handle("/api/server/stop", h(func(w http.ResponseWriter, r *http.Request) { llmStop(); writeJSON(w, serverStatus()) }))
	mux.Handle("/api/log", h(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]interface{}{"lines": tailLog(30)})
	}))
	mux.Handle("/api/relay/stop", h(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"ok": true})
		go func() { time.Sleep(300 * time.Millisecond); llmStop(); os.Exit(0) }()
	}))

	mux.Handle("/api/storage", h(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, storages()) }))
	mux.Handle("/api/storage/use", h(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Path string `json:"path"`
		}
		if !readBody(w, r, &b) {
			return
		}
		if err := useStorage(b.Path); err != nil {
			ej(w, 400, err)
			return
		}
		writeJSON(w, storages())
	}))
	mux.Handle("/api/boot", h(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var b struct {
				Enabled bool `json:"enabled"`
			}
			if !readBody(w, r, &b) {
				return
			}
			if err := setBoot(b.Enabled); err != nil {
				ej(w, 400, err)
				return
			}
		}
		writeJSON(w, map[string]bool{"available": bootAvailable(), "enabled": bootEnabled()})
	}))
	mux.Handle("/api/models", h(func(w http.ResponseWriter, r *http.Request) {
		ms := listModels()
		for i := range ms {
			ms[i].Active = ms[i].Name == getCfg().Model
		}
		if ms == nil {
			ms = []LocalModel{}
		}
		writeJSON(w, ms)
	}))
	mux.Handle("/api/catalog", h(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, buildCatalog()) }))
	mux.Handle("/api/search", h(func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if q == "" || len(q) > 60 {
			jerr(w, 400, "bad_req")
			return
		}
		res, err := searchHF(q)
		if err != nil {
			jerr(w, 502, "search_fail", err.Error())
			return
		}
		writeJSON(w, res)
	}))
	mux.Handle("/api/repo", h(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if !reRepo.MatchString(id) {
			jerr(w, 400, "bad_name")
			return
		}
		fs, err := repoFiles(id)
		if err != nil {
			jerr(w, 502, "repo_read", err.Error())
			return
		}
		if fs == nil {
			fs = []RFile{}
		}
		writeJSON(w, fs)
	}))
	mux.Handle("/api/dl", h(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, dlState()) }))
	mux.Handle("/api/dl/start", h(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Repo string `json:"repo"`
			File string `json:"file"`
		}
		if !readBody(w, r, &b) {
			return
		}
		if !reRepo.MatchString(b.Repo) || !reFile.MatchString(b.File) {
			jerr(w, 400, "bad_name")
			return
		}
		// boyut ve sha doğrulaması için dosya listesinden alınır
		fs, err := repoFiles(b.Repo)
		if err != nil {
			jerr(w, 502, "repo_read", err.Error())
			return
		}
		for _, f := range fs {
			if f.Name == b.File {
				if err := startDL(b.Repo, b.File, f.Size, f.SHA); err != nil {
					ej(w, 409, err)
					return
				}
				writeJSON(w, dlState())
				return
			}
		}
		jerr(w, 404, "not_found")
	}))
	mux.Handle("/api/dl/cancel", h(func(w http.ResponseWriter, r *http.Request) {
		dlMu.Lock()
		if dlCancel != nil {
			dlCancel()
		}
		dlMu.Unlock()
		writeJSON(w, map[string]bool{"ok": true})
	}))
	mux.Handle("/api/models/use", h(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			File string `json:"file"`
		}
		if !readBody(w, r, &b) {
			return
		}
		if !reFile.MatchString(b.File) {
			jerr(w, 400, "bad_name")
			return
		}
		if _, err := os.Stat(filepath.Join(modelDir(), b.File)); err != nil {
			jerr(w, 404, "not_found")
			return
		}
		c := getCfg()
		c.Model = b.File
		setCfg(c)
		if err := llmStart(); err != nil {
			ej(w, 500, err)
			return
		}
		writeJSON(w, serverStatus())
	}))
	mux.Handle("/api/models/delete", h(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			File string `json:"file"`
		}
		if !readBody(w, r, &b) {
			return
		}
		if !reFile.MatchString(b.File) {
			jerr(w, 400, "bad_name")
			return
		}
		c := getCfg()
		if c.Model == b.File {
			llmStop()
			c.Model = ""
			setCfg(c)
		}
		if err := os.Remove(filepath.Join(modelDir(), b.File)); err != nil {
			ej(w, 500, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	}))
}

func main() {
	listen := flag.String("listen", ":8884", "listen address")
	ui := flag.String("ui", "ui", "phone page directory")
	flag.StringVar(&dataDir, "data", "/home/root/llm", "config, logs and default model directory")
	flag.StringVar(&initDir, "initd", initDir, "boot script directory (Homebrew Channel)")
	flag.StringVar(&llamaBin, "llama", "llama-server", "llama-server binary")
	flag.StringVar(&lunaBin, "luna", lunaBin, "luna-send binary (TV commands)")
	tokenFile := flag.String("token-file", "", "file the admin token is written to (read by the app)")
	flag.Parse()
	_, p, _ := net.SplitHostPort(*listen)
	port = p
	os.MkdirAll(dataDir, 0755)
	llmPort = freePort()
	loadCfg()
	loadAPI()
	newToken()
	initAdminToken(*tokenFile)
	go sampler()
	bu, _ := url.Parse("http://127.0.0.1:" + llmPort)
	proxy := httputil.NewSingleHostReverseProxy(bu)
	proxy.FlushInterval = -1
	proxy.ModifyResponse = func(r *http.Response) error {
		for k := range r.Header {
			if strings.HasPrefix(k, "Access-Control-") {
				r.Header.Del(k)
			}
		}
		return nil
	}
	only := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !local(r) {
				http.Error(w, "forbidden", 403)
				return
			}
			if !adminOK(r) {
				jerr(w, 401, "admin")
				return
			}
			h.ServeHTTP(w, r)
		})
	}
	mux := http.NewServeMux()
	routes(mux, only, proxy, *ui)
	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cors(w, r)
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		mux.ServeHTTP(w, r)
	})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() { <-sig; llmStop(); os.Exit(0) }()
	if bootEnabled() {
		setBoot(true) // port değiştiyse betiği güncelle
	}
	if c := getCfg(); c.Autostart && c.Model != "" {
		go func() { time.Sleep(500 * time.Millisecond); llmStart() }()
	}
	log.Printf("relay %s data=%s llama=%s", *listen, dataDir, llamaBin)
	log.Fatal(http.ListenAndServe(*listen, root))
}
