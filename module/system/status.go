package system

import (
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

// NetRateSummary 网络收发
func NetRateSummary() (uint64, uint64) {
	firstNetStat, err := net.IOCounters(false)
	if err != nil || len(firstNetStat) == 0 {
		return 0, 0
	}

	time.Sleep(1 * time.Second)

	secondNetStat, err := net.IOCounters(false)
	if err != nil || len(secondNetStat) == 0 {
		return 0, 0
	}

	sendPercent := secondNetStat[0].BytesSent - firstNetStat[0].BytesSent
	receivePercent := secondNetStat[0].BytesRecv - firstNetStat[0].BytesRecv

	return sendPercent, receivePercent
}

// CPUSummary get cpu usgae
func CPUSummary() (cores int, threads int, usage float64) {
	arr, err := cpu.Percent(time.Second, false)
	if err != nil || len(arr) == 0 {
		return
	}
	usage = arr[0]
	cores, _ = cpu.Counts(false)
	threads, _ = cpu.Counts(true)
	return
}

// MemSummary memory usage
func MemSummary() (used uint64, total uint64, usedPercent float64) {
	memstat, err := mem.VirtualMemory()
	if err != nil {
		return
	}
	total = memstat.Total
	used = memstat.Used
	usedPercent = memstat.UsedPercent
	return
}

// DiskSummary  disk summary , only stat root dir/
func DiskSummary() (used uint64, total uint64, usedPercent float64) {
	parts, err := disk.Partitions(false)
	if err != nil {
		return
	}

	for _, part := range parts {
		if part.Mountpoint == "/" {
			diskStat, _ := disk.Usage(part.Mountpoint)
			used = diskStat.Used
			total = diskStat.Total
			usedPercent = diskStat.UsedPercent
			break
		}
	}
	return
}

// LoadSummary load summary
func LoadSummary() (load1 float64, load5 float64, load15 float64) {
	stat, err := load.Avg()
	if err != nil {
		return
	}
	return stat.Load1, stat.Load5, stat.Load15
}

type SystemStatusInfo struct {
	CPUUsage        float64 `json:"cpu_usage"`
	CPUCores        int     `json:"cpu_cores"`
	CPUThreads      int     `json:"cpu_threads"`
	DiskUsed        uint64  `json:"disk_used"`
	DiskTotal       uint64  `json:"disk_total"`
	DiskUsedPercent float64 `json:"disk_used_percent"`
	MemUsed         uint64  `json:"mem_used"`
	MemTotal        uint64  `json:"mem_total"`
	MemUsedPercent  float64 `json:"mem_used_percent"`
	LoadAvg1        float64 `json:"load_avg_1"`
	LoadAvg5        float64 `json:"load_avg_5"`
	LoadAvg15       float64 `json:"load_avg_15"`
}

type NetLoadInfo struct {
	NetSent uint64 `json:"net_sent"`
	NetRecv uint64 `json:"net_recv"`
}

func GetNetLoadInfo() NetLoadInfo {
	netSent, netRecv := NetRateSummary()
	var ns NetLoadInfo
	ns.NetRecv = netRecv
	ns.NetSent = netSent
	return ns
}

func GetSystemStatusInfo() (si SystemStatusInfo, err error) {

	si.CPUCores, si.CPUThreads, si.CPUUsage = CPUSummary()

	diskUsed, diskTotal, diskUsedPercent := DiskSummary()
	si.DiskTotal = diskTotal
	si.DiskUsed = diskUsed
	si.DiskUsedPercent = diskUsedPercent

	memUsed, memTotal, memUsedPercent := MemSummary()
	si.MemTotal = memTotal
	si.MemUsed = memUsed
	si.MemUsedPercent = memUsedPercent

	load1, load5, load15 := LoadSummary()
	si.LoadAvg1 = load1
	si.LoadAvg5 = load5
	si.LoadAvg15 = load15
	return si, nil
}
