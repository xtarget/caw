package sysstats

import (
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/04mg/caw/internal/httpx"
)

type MemoryStats struct {
	UsedBytes  uint64  `json:"usedBytes"`
	TotalBytes uint64  `json:"totalBytes"`
	Percent    float64 `json:"percent"`
}

type DiskStats struct {
	UsedBytes  uint64  `json:"usedBytes"`
	TotalBytes uint64  `json:"totalBytes"`
	Percent    float64 `json:"percent"`
}

type Stats struct {
	CPUPercent float64     `json:"cpuPercent"`
	Memory     MemoryStats `json:"memory"`
	Disk       DiskStats   `json:"disk"`
	Available  bool        `json:"available"`
}

type sampler struct {
	mu        sync.Mutex
	prevTotal uint64
	prevIdle  uint64
	prevAt    time.Time
}

var defaultSampler = &sampler{}

// Get returns a fresh snapshot of host CPU, memory and root disk usage.
// CPU usage is computed from the delta between two /proc/stat samples.
func Get() Stats {
	return defaultSampler.get()
}

func (s *sampler) get() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()

	st := Stats{}
	total, idle, ok := readCPUSample()
	if ok {
		now := time.Now()
		if !s.prevAt.IsZero() && now.Sub(s.prevAt) < 5*time.Second {
			if dt, di := total-s.prevTotal, idle-s.prevIdle; total > s.prevTotal && dt > 0 && di <= dt {
				st.CPUPercent = round1(float64(dt-di) * 100 / float64(dt))
				st.Available = true
			}
		} else {
			// No recent sample: take a short baseline window.
			time.Sleep(150 * time.Millisecond)
			total2, idle2, ok2 := readCPUSample()
			if ok2 && total2 > total {
				if dt, di := total2-total, idle2-idle; dt > 0 && di <= dt {
					st.CPUPercent = round1(float64(dt-di) * 100 / float64(dt))
					st.Available = true
				}
				total, idle, now = total2, idle2, time.Now()
			}
		}
		s.prevTotal, s.prevIdle, s.prevAt = total, idle, now
	}

	if mem, ok := readMemory(); ok {
		st.Memory = mem
		st.Available = true
	}
	if disk, ok := readDisk(); ok {
		st.Disk = disk
		st.Available = true
	}
	return st
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func percent(used, total uint64) float64 {
	if total == 0 {
		return 0
	}
	return round1(float64(used) * 100 / float64(total))
}

func HandleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	httpx.RespondJSON(w, Get())
}

func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /system/stats", HandleStats)
}
