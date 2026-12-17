//go:build linux

package sysstats

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"syscall"
)

func readCPUSample() (total, idle uint64, ok bool) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)[1:]
		// user nice system idle iowait irq softirq steal
		if len(fields) < 4 {
			return 0, 0, false
		}
		limit := len(fields)
		if limit > 8 {
			limit = 8
		}
		vals := make([]uint64, limit)
		for i := 0; i < limit; i++ {
			v, err := strconv.ParseUint(fields[i], 10, 64)
			if err != nil {
				return 0, 0, false
			}
			vals[i] = v
		}
		for _, v := range vals {
			total += v
		}
		idle = vals[3]
		if len(vals) > 4 {
			idle += vals[4]
		}
		return total, idle, true
	}
	return 0, 0, false
}

func readMemory() (MemoryStats, bool) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemoryStats{}, false
	}
	defer f.Close()

	info := map[string]uint64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		v, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		info[key] = v * 1024 // values are in kB
	}

	total := info["MemTotal"]
	if total == 0 {
		return MemoryStats{}, false
	}
	avail, ok := info["MemAvailable"]
	if !ok {
		avail = info["MemFree"] + info["Buffers"] + info["Cached"]
	}
	if avail > total {
		avail = total
	}
	used := total - avail
	return MemoryStats{
		UsedBytes:  used,
		TotalBytes: total,
		Percent:    percent(used, total),
	}, true
}

func readDisk() (DiskStats, bool) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs("/", &fs); err != nil {
		return DiskStats{}, false
	}
	bsize := uint64(fs.Bsize)
	total := uint64(fs.Blocks) * bsize
	if total == 0 {
		return DiskStats{}, false
	}
	avail := uint64(fs.Bavail) * bsize
	if avail > total {
		avail = total
	}
	used := total - avail
	return DiskStats{
		UsedBytes:  used,
		TotalBytes: total,
		Percent:    percent(used, total),
	}, true
}
