package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"time"
)

type Config struct {
	Model     string `json:"model"`
	Ctx       int    `json:"ctx"`
	Threads   int    `json:"threads"`
	MaxTokens int    `json:"maxTokens"`
	Autostart bool   `json:"autostart"`
	System    string `json:"system"`
	ModelDir  string `json:"modelDir"`
	// TV komutları (sıfır değer = açık, eski ayar dosyaları da açık sayılır)
	TVCmdsOff    bool `json:"tvCmdsOff"`
	PhoneCmdsOff bool `json:"phoneCmdsOff"`
}

var (
	cfgMu    sync.Mutex
	cfg      = Config{Ctx: 1024, Threads: 3, MaxTokens: 256, Autostart: true, System: ""}
	dataDir  string
	llamaBin string
	llmPort  = "8885"

	llmMu      sync.Mutex
	llmCmd     *exec.Cmd
	llmModel   string
	llmStarted time.Time
)

func cfgPath() string { return filepath.Join(dataDir, "config.json") }

func loadCfg() {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	if b, err := os.ReadFile(cfgPath()); err == nil {
		json.Unmarshal(b, &cfg)
	}
	setModelDirVar(cfg.ModelDir)
	if cfg.Model == "" {
		if ms := listModelsIn(modelDirFor(cfg)); len(ms) > 0 {
			cfg.Model = ms[0].Name
		}
	}
	clampCfg(&cfg)
}

func clampCfg(c *Config) {
	if c.Threads < 1 {
		c.Threads = 1
	}
	if c.Threads > runtime.NumCPU() {
		c.Threads = runtime.NumCPU()
	}
	if c.Ctx < 256 {
		c.Ctx = 256
	}
	if c.Ctx > 8192 {
		c.Ctx = 8192
	}
	if c.MaxTokens < 32 {
		c.MaxTokens = 32
	}
	if c.MaxTokens > 2048 {
		c.MaxTokens = 2048
	}
	if len(c.System) > 600 {
		c.System = c.System[:600]
	}
}

func getCfg() Config {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	return cfg
}

func setCfg(c Config) {
	cfgMu.Lock()
	clampCfg(&c)
	cfg = c
	setModelDirVar(c.ModelDir)
	b, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(cfgPath(), b, 0644)
	cfgMu.Unlock()
}

func llmPID() int {
	llmMu.Lock()
	defer llmMu.Unlock()
	if llmCmd != nil && llmCmd.Process != nil {
		return llmCmd.Process.Pid
	}
	return 0
}

func llmRunning() bool { return llmPID() > 0 }

func llmReady() bool {
	c := http.Client{Timeout: 700 * time.Millisecond}
	r, err := c.Get("http://127.0.0.1:" + llmPort + "/health")
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}

func llmStart() error {
	c := getCfg()
	if c.Model == "" {
		return CodeErr{"no_model", ""}
	}
	if modelDirMissing() {
		return CodeErr{"storage_missing", ""}
	}
	mp := filepath.Join(modelDir(), c.Model)
	if _, err := os.Stat(mp); err != nil {
		return CodeErr{"no_file", ""}
	}
	llmStop()
	lf, err := os.Create(filepath.Join(dataDir, "server.log"))
	if err != nil {
		return CodeErr{"start_fail", err.Error()}
	}
	cmd := exec.Command(llamaBin, "-m", mp, "--host", "127.0.0.1", "--port", llmPort,
		"-c", strconv.Itoa(c.Ctx), "-t", strconv.Itoa(c.Threads), "-ngl", "0")
	cmd.Stdout, cmd.Stderr = lf, lf
	if err := cmd.Start(); err != nil {
		lf.Close()
		return CodeErr{"start_fail", err.Error()}
	}
	llmMu.Lock()
	llmCmd, llmModel, llmStarted = cmd, c.Model, time.Now()
	llmMu.Unlock()
	llmMu.Lock()
	llmWant = true
	llmMu.Unlock()
	go func() {
		werr := cmd.Wait()
		lf.Close()
		llmMu.Lock()
		crashed := llmCmd == cmd && llmWant
		if llmCmd == cmd {
			llmCmd = nil
		}
		llmMu.Unlock()
		if crashed {
			onCrash(werr)
		}
	}()
	return nil
}

// Motor beklenmedik şekilde kapanırsa (ör. bellek yetersizliği) 5 dakikada en fazla 3 kez yeniden başlatılır.
var (
	llmWant    bool
	crashCount int
	crashTimes []time.Time
	lastCrash  string
)

func onCrash(err error) {
	msg := "exit"
	if err != nil {
		msg = err.Error()
	}
	if b, e := os.ReadFile(filepath.Join(dataDir, "server.log")); e == nil {
		os.WriteFile(filepath.Join(dataDir, "server.crash.log"), b, 0644)
	}
	llmMu.Lock()
	crashCount++
	lastCrash = msg
	recent := []time.Time{}
	for _, t := range crashTimes {
		if time.Since(t) < 5*time.Minute {
			recent = append(recent, t)
		}
	}
	recent = append(recent, time.Now())
	crashTimes = recent
	n := len(recent)
	llmMu.Unlock()
	log.Printf("llama-server kapandı (%s), son 5 dk içinde %d. kez", msg, n)
	if n > 3 {
		llmMu.Lock()
		llmWant = false
		llmMu.Unlock()
		log.Printf("yeniden başlatma sınırına ulaşıldı, motor kapalı bırakıldı")
		return
	}
	time.Sleep(time.Duration(n*2) * time.Second)
	llmMu.Lock()
	still := llmWant && llmCmd == nil
	llmMu.Unlock()
	if still {
		if e := llmStart(); e != nil {
			log.Printf("yeniden başlatılamadı: %v", e)
		}
	}
}

func llmGone(cmd *exec.Cmd) bool {
	llmMu.Lock()
	defer llmMu.Unlock()
	return llmCmd != cmd
}

func llmStop() {
	llmMu.Lock()
	cmd := llmCmd
	llmWant = false
	llmMu.Unlock()
	if cmd == nil {
		return
	}
	cmd.Process.Signal(syscall.SIGTERM)
	for i := 0; i < 30 && !llmGone(cmd); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	if !llmGone(cmd) {
		cmd.Process.Kill()
		for i := 0; i < 20 && !llmGone(cmd); i++ {
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func serverStatus() map[string]interface{} {
	llmMu.Lock()
	up := 0
	if llmCmd != nil {
		up = int(time.Since(llmStarted).Seconds())
	}
	rm := llmModel
	cc, lc := crashCount, lastCrash
	llmMu.Unlock()
	run := llmRunning()
	return map[string]interface{}{"running": run, "ready": run && llmReady(), "model": getCfg().Model, "runningModel": rm, "uptime": up, "crashes": cc, "lastCrash": lc}
}
