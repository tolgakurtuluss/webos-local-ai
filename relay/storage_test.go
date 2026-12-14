package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func payload() []byte { return bytes.Repeat([]byte("yerel-0123456789"), 40000) } // 640 KB

func serve(t *testing.T, data []byte, honorRange bool) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !honorRange {
			r.Header.Del("Range")
		}
		http.ServeContent(w, r, "m.gguf", time.Time{}, bytes.NewReader(data))
	}))
}

func runOnce(t *testing.T, dir, sha string) DL {
	dlMu.Lock()
	dl = DL{Active: true, File: "m.gguf"}
	dlMu.Unlock()
	runDL(context.Background(), "a/b", "m.gguf", sha, filepath.Join(dir, "m.gguf"))
	return dlState()
}

func TestResumeDownload(t *testing.T) {
	for _, honor := range []bool{true, false} {
		data := payload()
		sum := sha256.Sum256(data)
		srv := serve(t, data, honor)
		hfBase = srv.URL
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "m.gguf.part"), data[:len(data)/3], 0644)
		st := runOnce(t, dir, hex.EncodeToString(sum[:]))
		srv.Close()
		if !st.Finished || st.Err != "" {
			t.Fatalf("honorRange=%v: not finished: %+v", honor, st)
		}
		if st.Resumed != honor {
			t.Errorf("honorRange=%v: resumed=%v", honor, st.Resumed)
		}
		got, _ := os.ReadFile(filepath.Join(dir, "m.gguf"))
		if !bytes.Equal(got, data) {
			t.Fatalf("honorRange=%v: content mismatch (%d bytes)", honor, len(got))
		}
	}
}

func TestDownloadBadSHA(t *testing.T) {
	srv := serve(t, payload(), true)
	defer srv.Close()
	hfBase = srv.URL
	dir := t.TempDir()
	st := runOnce(t, dir, strings.Repeat("0", 64))
	if st.Err != "dl_sha" {
		t.Fatalf("want dl_sha, got %+v", st)
	}
	if _, err := os.Stat(filepath.Join(dir, "m.gguf.part")); !os.IsNotExist(err) {
		t.Fatal("bad part file must be removed")
	}
}

func TestStorageSelection(t *testing.T) {
	dataDir = t.TempDir()
	usb := t.TempDir()
	mp := filepath.Join(usb, "tmp", "usb", "sda", "sda1")
	os.MkdirAll(mp, 0755)
	mounts := filepath.Join(t.TempDir(), "mounts")
	os.WriteFile(mounts, []byte("/dev/sda1 "+mp+" vfat rw 0 0\nproc /proc proc rw 0 0\n"), 0644)
	mountsFile = mounts
	usbPrefixes = []string{filepath.Join(usb, "tmp", "usb") + "/"}
	setModelDirVar("")
	cfg = Config{Ctx: 1024, Threads: 1, MaxTokens: 256}

	list := storages()
	if len(list) != 2 || list[0].Kind != "internal" || list[1].Kind != "usb" || !list[0].Selected {
		t.Fatalf("unexpected list: %+v", list)
	}
	if err := useStorage("/etc"); err == nil {
		t.Fatal("arbitrary path must be rejected")
	}
	if err := useStorage(list[1].Path); err != nil {
		t.Fatal(err)
	}
	if modelDir() != list[1].Path {
		t.Fatalf("modelDir=%s", modelDir())
	}
	os.WriteFile(filepath.Join(modelDir(), "x.gguf"), []byte("x"), 0644)
	if n := len(listModels()); n != 1 {
		t.Fatalf("listModels=%d", n)
	}
	c := getCfg()
	c.Model = "x.gguf"
	setCfg(c)
	// USB çıkarıldı
	os.RemoveAll(mp)
	if !modelDirMissing() || modelDir() != dataDir {
		t.Fatal("missing USB must fall back and be reported")
	}
	if err := llmStart(); err == nil || err.(CodeErr).Code != "storage_missing" {
		t.Fatalf("llmStart on missing storage: %v", err)
	}
}

func TestBootScript(t *testing.T) {
	initDir = filepath.Join(t.TempDir(), "init.d")
	if bootAvailable() || setBoot(true) == nil {
		t.Fatal("no init.d dir: must be unavailable")
	}
	os.MkdirAll(initDir, 0755)
	llamaBin = "/media/developer/apps/usr/palm/applications/com.tk.localai/bin/llama-server-armv7"
	port = "8884"
	if err := setBoot(true); err != nil || !bootEnabled() {
		t.Fatal("enable failed", err)
	}
	b, _ := os.ReadFile(filepath.Join(initDir, initName))
	if !strings.Contains(string(b), "com.tk.localai/start.sh\" start 8884") {
		t.Fatalf("script: %s", b)
	}
	fi, _ := os.Stat(filepath.Join(initDir, initName))
	if fi.Mode()&0111 == 0 {
		t.Fatal("script must be executable")
	}
	if setBoot(false) != nil || bootEnabled() {
		t.Fatal("disable failed")
	}
}
