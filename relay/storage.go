package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
)

// Modellerin durduğu klasör. Boşsa dataDir kullanılır (TV'nin iç belleği).
// cfgMu ile karışmasın diye ayrı bir kilitle tutulur.
var (
	mdMu   sync.Mutex
	mdPath string
)

func setModelDirVar(p string) {
	mdMu.Lock()
	mdPath = p
	mdMu.Unlock()
}

func modelDir() string {
	mdMu.Lock()
	p := mdPath
	mdMu.Unlock()
	if p != "" {
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			return p
		}
	}
	return dataDir
}

// modelDirMissing: seçili klasör yoksa (ör. USB çıkarıldı) true.
func modelDirMissing() bool {
	mdMu.Lock()
	p := mdPath
	mdMu.Unlock()
	if p == "" {
		return false
	}
	fi, err := os.Stat(p)
	return err != nil || !fi.IsDir()
}

type Storage struct {
	Path     string  `json:"path"`
	Kind     string  `json:"kind"` // internal | usb
	Label    string  `json:"label"`
	Free     float64 `json:"free"`
	Total    float64 `json:"total"`
	Selected bool    `json:"selected"`
	Models   int     `json:"models"`
}

const storageSub = "yerel-models"

var (
	mountsFile  = "/proc/mounts"
	usbPrefixes = []string{"/tmp/usb/", "/media/usb", "/mnt/usb", "/run/media/"}
	usbFS       = map[string]bool{"vfat": true, "exfat": true, "ntfs": true, "ntfs3": true, "fuseblk": true, "ext2": true, "ext3": true, "ext4": true, "texfat": true, "tntfs": true}
)

func diskStat(p string) (free, total float64) {
	var st syscall.Statfs_t
	if syscall.Statfs(p, &st) == nil {
		free = float64(st.Bavail) * float64(st.Bsize) / 1048576
		total = float64(st.Blocks) * float64(st.Bsize) / 1048576
	}
	return
}

func countModels(dir string) int {
	n := 0
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".gguf") {
			n++
		}
	}
	return n
}

// usbMounts: /proc/mounts içinden USB benzeri bağlama noktaları.
func usbMounts() []string {
	f, err := os.Open(mountsFile)
	if err != nil {
		return nil
	}
	defer f.Close()
	seen := map[string]bool{}
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Fields(sc.Text())
		if len(p) < 3 || !usbFS[p[2]] {
			continue
		}
		mp := strings.ReplaceAll(p[1], "\\040", " ")
		ok := false
		for _, pre := range usbPrefixes {
			if strings.HasPrefix(mp, pre) {
				ok = true
			}
		}
		if ok && !seen[mp] {
			seen[mp] = true
			out = append(out, mp)
		}
	}
	sort.Strings(out)
	return out
}

func storages() []Storage {
	cur := modelDir()
	free, total := diskStat(dataDir)
	list := []Storage{{Path: dataDir, Kind: "internal", Label: "TV", Free: free, Total: total, Selected: cur == dataDir, Models: countModels(dataDir)}}
	for _, mp := range usbMounts() {
		p := filepath.Join(mp, storageSub)
		fr, tt := diskStat(mp)
		list = append(list, Storage{Path: p, Kind: "usb", Label: filepath.Base(mp), Free: fr, Total: tt, Selected: cur == p, Models: countModels(p)})
	}
	mdMu.Lock()
	sel := mdPath
	mdMu.Unlock()
	if sel != "" && modelDirMissing() {
		list = append(list, Storage{Path: sel, Kind: "missing", Label: filepath.Base(filepath.Dir(sel)), Selected: true})
	}
	return list
}

// useStorage: yalnızca listede görünen bir konum seçilebilir.
func useStorage(path string) error {
	for _, s := range storages() {
		if s.Path != path || s.Kind == "missing" {
			continue
		}
		if s.Kind == "usb" {
			if err := os.MkdirAll(path, 0755); err != nil {
				return CodeErr{"dl_write", err.Error()}
			}
			path2 := filepath.Join(path, ".yerel-write-test")
			if err := os.WriteFile(path2, []byte("ok"), 0644); err != nil {
				return CodeErr{"readonly", err.Error()}
			}
			os.Remove(path2)
		}
		c := getCfg()
		if s.Kind == "internal" {
			c.ModelDir = ""
		} else {
			c.ModelDir = path
		}
		if c.Model != "" {
			if _, err := os.Stat(filepath.Join(modelDirFor(c), c.Model)); err != nil {
				c.Model = ""
			}
		}
		if c.Model == "" {
			if ms := listModelsIn(modelDirFor(c)); len(ms) > 0 {
				c.Model = ms[0].Name
			}
		}
		llmStop()
		setCfg(c)
		return nil
	}
	return CodeErr{"not_found", ""}
}

func modelDirFor(c Config) string {
	if c.ModelDir == "" {
		return dataDir
	}
	return c.ModelDir
}

// ---- TV açılışında otomatik başlatma (Homebrew Channel init.d) ----

var initDir = "/var/lib/webosbrew/init.d"

const initName = "yerel"

func bootAvailable() bool {
	fi, err := os.Stat(initDir)
	return err == nil && fi.IsDir()
}

func bootEnabled() bool {
	_, err := os.Stat(filepath.Join(initDir, initName))
	return err == nil
}

func appDir() string { return filepath.Dir(filepath.Dir(llamaBin)) }

func setBoot(on bool) error {
	if !bootAvailable() {
		return CodeErr{"boot_na", ""}
	}
	p := filepath.Join(initDir, initName)
	if !on {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return CodeErr{"dl_write", err.Error()}
		}
		return nil
	}
	script := fmt.Sprintf("#!/bin/sh\n# YEREL: TV acilisinda arka plan servisini baslatir (Ayarlar'dan kapatilabilir)\nsh %q start %s >/dev/null 2>&1 &\n",
		filepath.Join(appDir(), "start.sh"), port)
	if err := os.WriteFile(p, []byte(script), 0755); err != nil {
		return CodeErr{"dl_write", err.Error()}
	}
	return nil
}
