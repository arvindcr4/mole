package status

import (
	"fmt"
	"runtime"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

type Snapshot struct {
	// System
	Hostname string
	OS       string
	Kernel   string
	Uptime   time.Duration
	Arch     string

	// CPU
	CPUModel   string
	CPUCores   int
	CPUPercent float64
	LoadAvg    [3]float64

	// Memory
	MemTotal     uint64
	MemUsed      uint64
	MemPercent   float64
	SwapTotal    uint64
	SwapUsed     uint64
	SwapPercent  float64

	// Disk
	Disks []DiskInfo

	// Network
	NetRx uint64
	NetTx uint64

	// Health
	HealthScore int
}

type DiskInfo struct {
	Mount   string
	Total   uint64
	Used    uint64
	Percent float64
	FSType  string
}

func Collect() Snapshot {
	var s Snapshot

	// Host info
	if info, err := host.Info(); err == nil {
		s.Hostname = info.Hostname
		s.OS = info.Platform + " " + info.PlatformVersion
		s.Kernel = info.KernelVersion
		s.Uptime = time.Duration(info.Uptime) * time.Second
	}
	s.Arch = runtime.GOARCH

	// CPU
	if cpus, err := cpu.Info(); err == nil && len(cpus) > 0 {
		s.CPUModel = cpus[0].ModelName
		s.CPUCores = int(cpus[0].Cores)
	}
	if pcts, err := cpu.Percent(0, false); err == nil && len(pcts) > 0 {
		s.CPUPercent = pcts[0]
	}
	if avg, err := load.Avg(); err == nil {
		s.LoadAvg = [3]float64{avg.Load1, avg.Load5, avg.Load15}
	}

	// Memory
	if v, err := mem.VirtualMemory(); err == nil {
		s.MemTotal = v.Total
		s.MemUsed = v.Used
		s.MemPercent = v.UsedPercent
	}
	if sw, err := mem.SwapMemory(); err == nil {
		s.SwapTotal = sw.Total
		s.SwapUsed = sw.Used
		if sw.Total > 0 {
			s.SwapPercent = sw.UsedPercent
		}
	}

	// Disks
	if parts, err := disk.Partitions(false); err == nil {
		seen := make(map[string]bool)
		for _, p := range parts {
			if seen[p.Device] {
				continue
			}
			seen[p.Device] = true
			if u, err := disk.Usage(p.Mountpoint); err == nil {
				s.Disks = append(s.Disks, DiskInfo{
					Mount:   p.Mountpoint,
					Total:   u.Total,
					Used:    u.Used,
					Percent: u.UsedPercent,
					FSType:  p.Fstype,
				})
			}
		}
	}

	// Network (cumulative counters)
	if counters, err := net.IOCounters(false); err == nil && len(counters) > 0 {
		s.NetRx = counters[0].BytesRecv
		s.NetTx = counters[0].BytesSent
	}

	// Health score
	s.HealthScore = calcHealth(s)

	return s
}

func calcHealth(s Snapshot) int {
	score := 100

	// CPU penalty
	if s.CPUPercent > 90 {
		score -= 30
	} else if s.CPUPercent > 70 {
		score -= 15
	} else if s.CPUPercent > 50 {
		score -= 5
	}

	// Memory penalty
	if s.MemPercent > 90 {
		score -= 30
	} else if s.MemPercent > 80 {
		score -= 15
	} else if s.MemPercent > 70 {
		score -= 5
	}

	// Disk penalty (worst disk)
	for _, d := range s.Disks {
		if d.Percent > 95 {
			score -= 25
			break
		} else if d.Percent > 85 {
			score -= 10
			break
		}
	}

	// Swap penalty
	if s.SwapPercent > 50 {
		score -= 10
	}

	if score < 0 {
		score = 0
	}
	return score
}

func FormatUptime(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	}
	return fmt.Sprintf("%dh %dm", hours, mins)
}

func FormatBytes(b uint64) string {
	return humanize.Bytes(b)
}
