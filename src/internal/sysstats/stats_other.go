//go:build !linux

package sysstats

// Host stats are collected from /proc and statfs on Linux. On other platforms
// the status bar widget stays hidden until platform collectors are added.

func readCPUSample() (total, idle uint64, ok bool) {
	return 0, 0, false
}

func readMemory() (MemoryStats, bool) {
	return MemoryStats{}, false
}

func readDisk() (DiskStats, bool) {
	return DiskStats{}, false
}
