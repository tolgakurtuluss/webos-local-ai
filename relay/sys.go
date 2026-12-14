package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Sample struct {
	T        int64     `json:"t"`
	CPU      float64   `json:"cpu"`
	Cores    []float64 `json:"cores"`
	MemUsed  float64   `json:"mu"`
	MemTotal float64   `json:"mt"`
	MemAvail float64   `json:"ma"`
	SwapUsed float64   `json:"su"`
	SwapTot  float64   `json:"st"`
	LlmRSS   float64   `json:"rss"`
	LlmCPU   float64   `json:"lcpu"`
	Temp     float64   `json:"temp"`
	Load     float64   `json:"load"`
}

type Check struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Need  string `json:"need"`
	Level string `json:"level"`
}

type Device struct {
	Arch       string  `json:"arch"`
	Kernel     string  `json:"kernel"`
	CPU        string  `json:"cpu"`
	Cores      int     `json:"cores"`
	MemTotal   float64 `json:"memTotal"`
	MemAvail   float64 `json:"memAvail"`
	SwapTotal  float64 `json:"swapTotal"`
	SwapFree   float64 `json:"swapFree"`
	DiskFree   float64 `json:"diskFree"`
	Uptime     float64 `json:"uptime"`
	Checks     []Check `json:"checks"`
	VerdictLvl string  `json:"verdictLevel"`
	MaxModelMB float64 `json:"maxModelMB"`
}

var (
	smu  sync.Mutex
	ring []Sample
)

func cpuTimes() [][2]uint64 {
	b, _ := os.ReadFile("/proc/stat")
	var out [][2]uint64
	for _, ln := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(ln, "cpu") {
			continue
		}
		f := strings.Fields(ln)
		if len(f) < 5 {
			continue
		}
		var tot, idle uint64
		for i := 1; i < len(f) && i <= 8; i++ {
			v, _ := strconv.ParseUint(f[i], 10, 64)
			tot += v
			if i == 4 || i == 5 {
				idle += v
			}
		}
		out = append(out, [2]uint64{tot, idle})
	}
	return out
}

func memInfo() map[string]float64 {
	m := map[string]float64{}
	b, _ := os.ReadFile("/proc/meminfo")
	for _, ln := range strings.Split(string(b), "\n") {
		p := strings.Fields(ln)
		if len(p) >= 2 {
			v, _ := strconv.ParseFloat(p[1], 64)
			m[strings.TrimSuffix(p[0], ":")] = v / 1024
		}
	}
	if _, ok := m["MemAvailable"]; !ok {
		m["MemAvailable"] = m["MemFree"] + m["Buffers"] + m["Cached"]
	}
	return m
}

func procInfo(pid int) (rssMB float64, ticks uint64) {
	if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid)); err == nil {
		for _, ln := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(ln, "VmRSS:") {
				p := strings.Fields(ln)
				if len(p) >= 2 {
					v, _ := strconv.ParseFloat(p[1], 64)
					rssMB = v / 1024
				}
			}
		}
	}
	if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
		s := string(b)
		if i := strings.LastIndex(s, ")"); i > 0 {
			f := strings.Fields(s[i+1:])
			if len(f) > 12 {
				u, _ := strconv.ParseUint(f[11], 10, 64)
				k, _ := strconv.ParseUint(f[12], 10, 64)
				ticks = u + k
			}
		}
	}
	return
}

func readTemp() float64 {
	best := 0.0
	for i := 0; i < 10; i++ {
		b, err := os.ReadFile(fmt.Sprintf("/sys/class/thermal/thermal_zone%d/temp", i))
		if err != nil {
			continue
		}
		v, _ := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
		if v > 1000 {
			v /= 1000
		}
		if v > best && v < 150 {
			best = v
		}
	}
	return best
}

func loadAvg() float64 {
	b, _ := os.ReadFile("/proc/loadavg")
	f := strings.Fields(string(b))
	if len(f) > 0 {
		v, _ := strconv.ParseFloat(f[0], 64)
		return v
	}
	return 0
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func sampler() {
	prev := cpuTimes()
	var prevTicks uint64
	prevT := time.Now()
	for range time.Tick(time.Second) {
		cur := cpuTimes()
		s := Sample{T: time.Now().Unix()}
		for i := range cur {
			if i >= len(prev) {
				break
			}
			dt := float64(cur[i][0] - prev[i][0])
			di := float64(cur[i][1] - prev[i][1])
			p := 0.0
			if dt > 0 {
				p = clamp((1 - di/dt) * 100)
			}
			if i == 0 {
				s.CPU = p
			} else {
				s.Cores = append(s.Cores, p)
			}
		}
		prev = cur
		m := memInfo()
		s.MemTotal, s.MemAvail = m["MemTotal"], m["MemAvailable"]
		s.MemUsed = s.MemTotal - s.MemAvail
		s.SwapTot, s.SwapUsed = m["SwapTotal"], m["SwapTotal"]-m["SwapFree"]
		if pid := llmPID(); pid > 0 {
			rss, ticks := procInfo(pid)
			s.LlmRSS = rss
			el := time.Since(prevT).Seconds()
			if prevTicks > 0 && ticks >= prevTicks && el > 0 {
				s.LlmCPU = float64(ticks-prevTicks) / 100 / el * 100
			}
			prevTicks = ticks
		} else {
			prevTicks = 0
		}
		prevT = time.Now()
		s.Temp, s.Load = readTemp(), loadAvg()
		smu.Lock()
		ring = append(ring, s)
		if len(ring) > 120 {
			ring = ring[len(ring)-120:]
		}
		smu.Unlock()
	}
}

func lastSamples(n int) []Sample {
	smu.Lock()
	defer smu.Unlock()
	if n > len(ring) {
		n = len(ring)
	}
	return append([]Sample{}, ring[len(ring)-n:]...)
}

func device() Device {
	d := Device{Arch: runtime.GOARCH, Cores: runtime.NumCPU()}
	if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		d.Kernel = strings.TrimSpace(string(b))
	}
	neon := runtime.GOARCH != "arm"
	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, ln := range strings.Split(string(b), "\n") {
			l := strings.ToLower(ln)
			if d.CPU == "" && (strings.HasPrefix(l, "model name") || strings.HasPrefix(l, "hardware")) {
				if i := strings.Index(ln, ":"); i > 0 {
					d.CPU = strings.TrimSpace(ln[i+1:])
				}
			}
			if strings.HasPrefix(l, "features") && strings.Contains(l, "neon") {
				neon = true
			}
		}
	}
	m := memInfo()
	d.MemTotal, d.MemAvail = m["MemTotal"], m["MemAvailable"]
	d.SwapTotal, d.SwapFree = m["SwapTotal"], m["SwapFree"]
	var st syscall.Statfs_t
	if syscall.Statfs(modelDir(), &st) == nil {
		d.DiskFree = float64(st.Bavail) * float64(st.Bsize) / 1048576
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		f := strings.Fields(string(b))
		if len(f) > 0 {
			d.Uptime, _ = strconv.ParseFloat(f[0], 64)
		}
	}
	lvl := func(ok, warn bool) string {
		if ok {
			return "ok"
		}
		if warn {
			return "warn"
		}
		return "bad"
	}
	arch := d.Arch
	if arch == "arm" && neon {
		arch = "ARMv7 + NEON"
	}
	d.Checks = []Check{
		{"arch", arch, "ARM NEON / ARM64 / x86-64", lvl(neon, runtime.GOARCH == "arm")},
		{"cores", strconv.Itoa(d.Cores), "≥ 2", lvl(d.Cores >= 2, d.Cores == 1)},
		{"mem", fmt.Sprintf("%.0f MB", d.MemTotal), "≥ 700 MB", lvl(d.MemTotal >= 700, d.MemTotal >= 400)},
		{"avail", fmt.Sprintf("%.0f MB", d.MemAvail), "≥ 200 MB", lvl(d.MemAvail >= 200, d.MemAvail >= 120)},
		{"disk", fmt.Sprintf("%.0f MB", d.DiskFree), "≥ 500 MB", lvl(d.DiskFree >= 500, d.DiskFree >= 150)},
	}
	d.VerdictLvl = "ok"
	for _, c := range d.Checks {
		if c.Level == "bad" {
			d.VerdictLvl = "bad"
			break
		}
		if c.Level == "warn" {
			d.VerdictLvl = "warn"
		}
	}
	d.MaxModelMB = (d.MemAvail + llmRSSNow() + d.SwapFree*0.5 - 40) / 1.25
	if d.MaxModelMB < 0 {
		d.MaxModelMB = 0
	}
	return d
}

func llmRSSNow() float64 {
	if pid := llmPID(); pid > 0 {
		r, _ := procInfo(pid)
		return r
	}
	return 0
}

func fit(sizeBytes int64) string {
	d := device()
	mb := float64(sizeBytes) / 1048576
	need := mb*1.25 + 40
	avail := d.MemAvail + llmRSSNow()
	if mb+60 > d.DiskFree {
		return "disk"
	}
	if need <= avail*0.9 {
		return "ok"
	}
	if d.SwapTotal > 0 && need <= avail+d.SwapFree*0.5 {
		return "swap"
	}
	return "no"
}
