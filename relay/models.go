package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed ca.pem
var caPEM []byte

var (
	hfBase = "https://huggingface.co"
	reRepo = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*/[A-Za-z0-9][A-Za-z0-9._-]*$`)
	reFile = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*\.gguf$`)
	apiHC  = newHC(20 * time.Second)
	dlHC   = newHC(0)
)

func newHC(to time.Duration) *http.Client {
	pool, _ := x509.SystemCertPool()
	if pool == nil {
		pool = x509.NewCertPool()
	}
	pool.AppendCertsFromPEM(caPEM)
	return &http.Client{Timeout: to, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool}, Proxy: http.ProxyFromEnvironment}}
}

type LocalModel struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Active bool   `json:"active"`
}

func listModels() []LocalModel { return listModelsIn(modelDir()) }

func listModelsIn(dir string) []LocalModel {
	var out []LocalModel
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".gguf") {
			if fi, err := e.Info(); err == nil {
				out = append(out, LocalModel{Name: e.Name(), Size: fi.Size()})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

type RFile struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	SHA       string `json:"sha,omitempty"`
	Fit       string `json:"fit"`
	Installed bool   `json:"installed"`
}

type cached struct {
	t time.Time
	f []RFile
}

var (
	rcMu sync.Mutex
	rc   = map[string]cached{}
)

func repoFiles(repo string) ([]RFile, error) {
	rcMu.Lock()
	c, ok := rc[repo]
	rcMu.Unlock()
	if !ok || time.Since(c.t) > 10*time.Minute {
		resp, err := apiHC.Get(hfBase + "/api/models/" + repo + "/tree/main")
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		var items []struct {
			Type string `json:"type"`
			Path string `json:"path"`
			Size int64  `json:"size"`
			LFS  *struct {
				OID  string `json:"oid"`
				Size int64  `json:"size"`
			} `json:"lfs"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
			return nil, err
		}
		var fs []RFile
		for _, it := range items {
			l := strings.ToLower(it.Path)
			if it.Type != "file" || !strings.HasSuffix(l, ".gguf") || strings.Contains(it.Path, "/") ||
				strings.Contains(l, "-of-") || strings.Contains(l, "mmproj") || !reFile.MatchString(it.Path) {
				continue
			}
			f := RFile{Name: it.Path, Size: it.Size}
			if it.LFS != nil {
				f.SHA = it.LFS.OID
				if it.LFS.Size > 0 {
					f.Size = it.LFS.Size
				}
			}
			fs = append(fs, f)
		}
		sort.Slice(fs, func(i, j int) bool { return fs[i].Size < fs[j].Size })
		c = cached{time.Now(), fs}
		rcMu.Lock()
		rc[repo] = c
		rcMu.Unlock()
	}
	out := make([]RFile, len(c.f))
	for i, f := range c.f {
		f.Fit = fit(f.Size)
		_, err := os.Stat(filepath.Join(modelDir(), f.Name))
		f.Installed = err == nil
		out[i] = f
	}
	return out, nil
}

var catalog = []struct{ Repo, Pref, Name, Note string }{
	{"backpack-run/SmolLM2-135M-Instruct-GGUF", "q4_k_m", "SmolLM2 135M", "n135"},
	{"DevQuasar/HuggingFaceTB.SmolLM2-360M-Instruct-GGUF", "q4_k_m", "SmolLM2 360M", "n360"},
	{"Qwen/Qwen2.5-0.5B-Instruct-GGUF", "q4_k_m", "Qwen2.5 0.5B", "n05"},
	{"unsloth/gemma-3-1b-it-GGUF", "q4_k_m", "Gemma 3 1B", "n1b"},
	{"bartowski/Llama-3.2-1B-Instruct-GGUF", "q4_k_m", "Llama 3.2 1B", "n1b"},
}

type CatItem struct {
	Repo      string `json:"repo"`
	Name      string `json:"name"`
	Note      string `json:"note"`
	File      string `json:"file"`
	Size      int64  `json:"size"`
	SHA       string `json:"sha,omitempty"`
	Fit       string `json:"fit"`
	Installed bool   `json:"installed"`
}

func buildCatalog() []CatItem {
	res := make([]*CatItem, len(catalog))
	var wg sync.WaitGroup
	for i, c := range catalog {
		wg.Add(1)
		go func(i int, c struct{ Repo, Pref, Name, Note string }) {
			defer wg.Done()
			fs, err := repoFiles(c.Repo)
			if err != nil {
				return
			}
			for _, f := range fs {
				if strings.Contains(strings.ToLower(f.Name), c.Pref) {
					res[i] = &CatItem{c.Repo, c.Name, c.Note, f.Name, f.Size, f.SHA, f.Fit, f.Installed}
					return
				}
			}
		}(i, c)
	}
	wg.Wait()
	out := []CatItem{}
	for _, r := range res {
		if r != nil {
			out = append(out, *r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Size < out[j].Size })
	return out
}

func searchHF(q string) (interface{}, error) {
	u := hfBase + "/api/models?filter=gguf&sort=downloads&direction=-1&limit=15&search=" + url.QueryEscape(q)
	resp, err := apiHC.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var items []struct {
		ID        string `json:"id"`
		Downloads int    `json:"downloads"`
		Likes     int    `json:"likes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, it := range items {
		out = append(out, map[string]interface{}{"id": it.ID, "downloads": it.Downloads, "likes": it.Likes})
	}
	return out, nil
}

type DL struct {
	Active    bool    `json:"active"`
	Finished  bool    `json:"finished"`
	Repo      string  `json:"repo"`
	File      string  `json:"file"`
	Done      int64   `json:"done"`
	Total     int64   `json:"total"`
	Speed     float64 `json:"speed"`
	Err       string  `json:"err"`
	ErrDet    string  `json:"errDetail"`
	Resumed   bool    `json:"resumed"`
	Verifying bool    `json:"verifying"`
}

var (
	dlMu     sync.Mutex
	dl       DL
	dlCancel context.CancelFunc
)

func dlState() DL {
	dlMu.Lock()
	defer dlMu.Unlock()
	return dl
}

func startDL(repo, file string, size int64, sha string) error {
	if !reRepo.MatchString(repo) || !reFile.MatchString(file) {
		return CodeErr{"bad_name", ""}
	}
	if modelDirMissing() {
		return CodeErr{"storage_missing", ""}
	}
	dst := filepath.Join(modelDir(), file)
	if _, err := os.Stat(dst); err == nil {
		return CodeErr{"exists", ""}
	}
	var have int64
	if fi, err := os.Stat(dst + ".part"); err == nil {
		have = fi.Size()
	}
	if d := device(); size > 0 && float64(size-have)/1048576+50 > d.DiskFree {
		return CodeErr{"disk", ""}
	}
	dlMu.Lock()
	if dl.Active {
		dlMu.Unlock()
		return CodeErr{"busy", ""}
	}
	ctx, cancel := context.WithCancel(context.Background())
	dlCancel = cancel
	dl = DL{Active: true, Repo: repo, File: file, Total: size}
	dlMu.Unlock()
	go runDL(ctx, repo, file, sha, dst)
	return nil
}

func runDL(ctx context.Context, repo, file, sha, dst string) {
	fail := func(m string, det ...string) {
		dlMu.Lock()
		dl.Active, dl.Err = false, m
		if len(det) > 0 {
			dl.ErrDet = det[0]
		}
		dlMu.Unlock()
	}
	part := dst + ".part"
	h := sha256.New()
	// Önceki yarım indirme varsa önce mevcut kısmı özetle, sonra kaldığı yerden iste.
	var have int64
	if pf, err := os.Open(part); err == nil {
		dlMu.Lock()
		dl.Verifying = true
		dlMu.Unlock()
		n, err := io.Copy(h, pf)
		pf.Close()
		dlMu.Lock()
		dl.Verifying = false
		dlMu.Unlock()
		if err == nil {
			have = n
		} else {
			h.Reset()
		}
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", hfBase+"/"+repo+"/resolve/main/"+file, nil)
	if have > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
	}
	resp, err := dlHC.Do(req)
	if err != nil {
		fail("dl_conn", err.Error())
		return
	}
	defer resp.Body.Close()
	var f *os.File
	switch {
	case have > 0 && resp.StatusCode == 206:
		f, err = os.OpenFile(part, os.O_WRONLY|os.O_APPEND, 0644)
	case resp.StatusCode == 416 && have > 0:
		// sunucu "zaten tamam" diyor: mevcut parçayı doğrula
		resp.Body.Close()
		finishDL(h, sha, part, dst, fail)
		return
	case resp.StatusCode == 200:
		have = 0
		h.Reset()
		f, err = os.Create(part)
	default:
		fail("dl_http", fmt.Sprint(resp.StatusCode))
		return
	}
	if err != nil {
		fail("dl_write", err.Error())
		return
	}
	dlMu.Lock()
	dl.Resumed = have > 0
	if resp.ContentLength > 0 {
		dl.Total = have + resp.ContentLength
	}
	dl.Done = have
	dlMu.Unlock()
	buf := make([]byte, 128<<10)
	done, lastDone := have, have
	last := time.Now()
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				fail("dl_write", werr.Error())
				return
			}
			h.Write(buf[:n])
			done += int64(n)
			dlMu.Lock()
			dl.Done = done
			if el := time.Since(last); el > time.Second {
				dl.Speed = float64(done-lastDone) / el.Seconds()
				last, lastDone = time.Now(), done
			}
			dlMu.Unlock()
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			if ctx.Err() != nil {
				os.Remove(part) // kullanıcı iptal etti: yarım dosyayı tutma
				fail("dl_cancel")
			} else {
				fail("dl_cut", rerr.Error()) // bağlantı koptu: .part kalır, tekrar indirince devam eder
			}
			return
		}
	}
	f.Close()
	finishDL(h, sha, part, dst, fail)
}

func finishDL(h hash.Hash, sha, part, dst string, fail func(string, ...string)) {
	if sha != "" && hex.EncodeToString(h.Sum(nil)) != sha {
		os.Remove(part)
		fail("dl_sha")
		return
	}
	if err := os.Rename(part, dst); err != nil {
		fail("dl_write", err.Error())
		return
	}
	dlMu.Lock()
	dl.Active, dl.Finished = false, true
	dlMu.Unlock()
}
