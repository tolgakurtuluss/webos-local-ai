package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminOK(t *testing.T) {
	adminToken = "secret"
	r := httptest.NewRequest("GET", "/api/server", nil)
	if adminOK(r) {
		t.Fatal("no token must fail")
	}
	r.Header.Set("X-Yerel-Admin", "secret")
	if !adminOK(r) {
		t.Fatal("header token must pass")
	}
	r2 := httptest.NewRequest("GET", "/api/events?a=secret", nil)
	if !adminOK(r2) {
		t.Fatal("query token must pass")
	}
	r3 := httptest.NewRequest("GET", "/api/events?a=wrong", nil)
	if adminOK(r3) {
		t.Fatal("wrong token must fail")
	}
}

func TestCORS(t *testing.T) {
	cases := []struct{ path, origin, want string }{
		{"/api/api", "http://evil.example", ""},
		{"/api/api", "null", "null"},
		{"/api/api", "file://", "file://"},
		{"/v1/chat/completions", "http://evil.example", "*"},
		{"/e/translate", "", "*"},
	}
	for _, c := range cases {
		r := httptest.NewRequest("OPTIONS", c.path, nil)
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		w := httptest.NewRecorder()
		cors(w, r)
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != c.want {
			t.Errorf("%s from %q: got %q want %q", c.path, c.origin, got, c.want)
		}
	}
}

func TestBrowserFromWeb(t *testing.T) {
	for o, want := range map[string]bool{"": false, "null": false, "file://": false, "http://evil.example": true} {
		r := httptest.NewRequest("GET", "/v1/models", nil)
		if o != "" {
			r.Header.Set("Origin", o)
		}
		if got := browserFromWeb(r); got != want {
			t.Errorf("origin %q: got %v", o, got)
		}
	}
}

func TestRateLimit(t *testing.T) {
	ip := "192.0.2.10"
	for i := 0; i < 9; i++ {
		noteFail(ip)
	}
	if tooManyFails(ip) {
		t.Fatal("9 failures must still be allowed")
	}
	noteFail(ip)
	if !tooManyFails(ip) {
		t.Fatal("10 failures must be limited")
	}
}

func TestNameValidation(t *testing.T) {
	for _, s := range []string{"../x", "/abs", ".hidden/x", "a/b/c"} {
		if reRepo.MatchString(s) {
			t.Errorf("repo %q must be rejected", s)
		}
	}
	if !reRepo.MatchString("Qwen/Qwen2.5-0.5B-Instruct-GGUF") {
		t.Error("valid repo rejected")
	}
	for _, s := range []string{"../a.gguf", ".x.gguf", "a.bin", "a/b.gguf"} {
		if reFile.MatchString(s) {
			t.Errorf("file %q must be rejected", s)
		}
	}
}

var _ = http.StatusOK
