package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const version = "0.6.0"

// CodeErr: arayüzde çevrilebilen hata kodu.
type CodeErr struct{ Code, Detail string }

func (e CodeErr) Error() string { return e.Code + " " + e.Detail }

type APIKey struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Key     string `json:"key"`
	Created int64  `json:"created"`
}

type Endpoint struct {
	Slug      string  `json:"slug"`
	System    string  `json:"system"`
	Template  string  `json:"template"`
	MaxTokens int     `json:"maxTokens"`
	Temp      float64 `json:"temp"`
}

type APIState struct {
	Enabled   bool       `json:"enabled"`
	Keys      []APIKey   `json:"keys"`
	Endpoints []Endpoint `json:"endpoints"`
}

var (
	apiMu   sync.Mutex
	apiSt   = APIState{Keys: []APIKey{}, Endpoints: []Endpoint{}}
	reSlug  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,30}$`)
	llmHTTP = &http.Client{Timeout: 180 * time.Second}
)

func apiPath() string { return filepath.Join(dataDir, "api.json") }

func loadAPI() {
	apiMu.Lock()
	defer apiMu.Unlock()
	if b, err := os.ReadFile(apiPath()); err == nil {
		json.Unmarshal(b, &apiSt)
	}
	if apiSt.Keys == nil {
		apiSt.Keys = []APIKey{}
	}
	if apiSt.Endpoints == nil {
		apiSt.Endpoints = []Endpoint{}
	}
}

func saveAPILocked() {
	b, _ := json.MarshalIndent(apiSt, "", "  ")
	os.WriteFile(apiPath(), b, 0600)
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func ej(w http.ResponseWriter, status int, err error) {
	if ce, ok := err.(CodeErr); ok {
		jerr(w, status, ce.Code, ce.Detail)
		return
	}
	jerr(w, status, "error", err.Error())
}

func authOK(r *http.Request) bool {
	k := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if k == "" {
		k = r.Header.Get("X-API-Key")
	}
	if k == "" {
		return false
	}
	apiMu.Lock()
	defer apiMu.Unlock()
	ok := false
	for _, e := range apiSt.Keys {
		if subtle.ConstantTimeCompare([]byte(k), []byte(e.Key)) == 1 {
			ok = true
		}
	}
	return ok
}

// apiGuard: yerel istekler serbest; ağdan gelenler için API açık ve anahtar geçerli olmalı.
func apiGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if local(r) && browserFromWeb(r) && !adminOK(r) && !authOK(r) {
			jerr(w, 401, "unauthorized")
			return
		}
		if !local(r) {
			apiMu.Lock()
			en := apiSt.Enabled
			apiMu.Unlock()
			if !en {
				jerr(w, 403, "api_disabled")
				return
			}
			if !authOK(r) {
				time.Sleep(300 * time.Millisecond)
				jerr(w, 401, "unauthorized")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func apiView() map[string]interface{} {
	apiMu.Lock()
	defer apiMu.Unlock()
	return map[string]interface{}{"enabled": apiSt.Enabled, "keys": apiSt.Keys, "endpoints": apiSt.Endpoints,
		"base": "http://" + lanIP() + ":" + port}
}

func apiMgmt(w http.ResponseWriter, r *http.Request) {
	op := strings.TrimPrefix(r.URL.Path, "/api/api")
	if op == "" || op == "/" {
		writeJSON(w, apiView())
		return
	}
	var b struct {
		Enabled   bool    `json:"enabled"`
		Name      string  `json:"name"`
		ID        string  `json:"id"`
		Slug      string  `json:"slug"`
		System    string  `json:"system"`
		Template  string  `json:"template"`
		MaxTokens int     `json:"maxTokens"`
		Temp      float64 `json:"temp"`
	}
	if !readBody(w, r, &b) {
		return
	}
	apiMu.Lock()
	switch op {
	case "/enable":
		apiSt.Enabled = b.Enabled
	case "/key/new":
		if len(apiSt.Keys) >= 10 {
			apiMu.Unlock()
			jerr(w, 409, "limit")
			return
		}
		n := strings.TrimSpace(b.Name)
		if n == "" || len(n) > 40 {
			n = "app-" + strconv.Itoa(len(apiSt.Keys)+1)
		}
		apiSt.Keys = append(apiSt.Keys, APIKey{ID: randHex(4), Name: n, Key: "sk-" + randHex(24), Created: time.Now().Unix()})
	case "/key/delete":
		ks := []APIKey{}
		for _, k := range apiSt.Keys {
			if k.ID != b.ID {
				ks = append(ks, k)
			}
		}
		apiSt.Keys = ks
	case "/ep/save":
		if !reSlug.MatchString(b.Slug) || len(b.System) > 2000 || len(b.Template) > 2000 {
			apiMu.Unlock()
			jerr(w, 400, "bad_req")
			return
		}
		if b.MaxTokens < 16 || b.MaxTokens > 2048 {
			b.MaxTokens = 256
		}
		if b.Temp <= 0 || b.Temp > 2 {
			b.Temp = 0.6
		}
		e := Endpoint{b.Slug, b.System, b.Template, b.MaxTokens, b.Temp}
		found := false
		for i := range apiSt.Endpoints {
			if apiSt.Endpoints[i].Slug == b.Slug {
				apiSt.Endpoints[i], found = e, true
			}
		}
		if !found {
			if len(apiSt.Endpoints) >= 20 {
				apiMu.Unlock()
				jerr(w, 409, "limit")
				return
			}
			apiSt.Endpoints = append(apiSt.Endpoints, e)
		}
	case "/ep/delete":
		es := []Endpoint{}
		for _, e := range apiSt.Endpoints {
			if e.Slug != b.Slug {
				es = append(es, e)
			}
		}
		apiSt.Endpoints = es
	default:
		apiMu.Unlock()
		jerr(w, 404, "not_found")
		return
	}
	saveAPILocked()
	apiMu.Unlock()
	writeJSON(w, apiView())
}

// /e/<slug>: kayıtlı şablonla tek seferlik üretim. Gövde: {"input":"..."}
func epHandler(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/e/")
	apiMu.Lock()
	var ep *Endpoint
	for i := range apiSt.Endpoints {
		if apiSt.Endpoints[i].Slug == slug {
			e := apiSt.Endpoints[i]
			ep = &e
		}
	}
	apiMu.Unlock()
	if ep == nil {
		jerr(w, 404, "not_found")
		return
	}
	var in struct {
		Input     string  `json:"input"`
		MaxTokens int     `json:"max_tokens"`
		Temp      float64 `json:"temperature"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32768)
	if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&in) != nil || strings.TrimSpace(in.Input) == "" {
		jerr(w, 400, "bad_req")
		return
	}
	if !llmReady() {
		jerr(w, 503, "not_ready")
		return
	}
	user := in.Input
	if ep.Template != "" {
		user = strings.ReplaceAll(ep.Template, "{input}", in.Input)
	}
	msgs := []map[string]string{}
	if ep.System != "" {
		msgs = append(msgs, map[string]string{"role": "system", "content": ep.System})
	}
	msgs = append(msgs, map[string]string{"role": "user", "content": user})
	mt, tp := ep.MaxTokens, ep.Temp
	if in.MaxTokens >= 16 && in.MaxTokens <= 2048 {
		mt = in.MaxTokens
	}
	if in.Temp > 0 && in.Temp <= 2 {
		tp = in.Temp
	}
	body, _ := json.Marshal(map[string]interface{}{"messages": msgs, "max_tokens": mt, "temperature": tp, "stream": false})
	resp, err := llmHTTP.Post("http://127.0.0.1:"+llmPort+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		jerr(w, 502, "upstream", err.Error())
		return
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage json.RawMessage `json:"usage"`
	}
	if resp.StatusCode != 200 || json.Unmarshal(raw, &out) != nil || len(out.Choices) == 0 {
		jerr(w, 502, "upstream", strconv.Itoa(resp.StatusCode))
		return
	}
	writeJSON(w, map[string]interface{}{"slug": slug, "output": strings.TrimSpace(out.Choices[0].Message.Content), "usage": out.Usage})
}

func freePort() string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "8885"
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}
