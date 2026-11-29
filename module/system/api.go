package system

import (
	"os"
	"runtime"

	"github.com/open-cmi/gobase/pkg/dev"
	"github.com/shirou/gopsutil/v4/host"
)

type SystemHostInfo struct {
	DevID         string  `json:"dev_id"`
	Hostname      string  `json:"hostname"`
	OS            string  `json:"os"`
	Arch          string  `json:"arch"`
	UptimeDays    uint64  `json:"uptime_days"`
	UptimeHours   uint64  `json:"uptime_hours"`
	UptimeMinutes uint64  `json:"uptime_minutes"`
	LoadAvg1      float64 `json:"load_avg_1"`
	LoadAvg5      float64 `json:"load_avg_5"`
	LoadAvg15     float64 `json:"load_avg_15"`
}

func GetBasicHostInfo() (si SystemHostInfo, err error) {
	si.DevID = dev.GetDeviceID()
	si.OS = runtime.GOOS
	si.Arch = runtime.GOARCH
	totalSeconds, _ := host.Uptime()
	si.UptimeDays = totalSeconds / 86400
	si.UptimeHours = (totalSeconds % 86400) / 3600
	si.UptimeMinutes = (totalSeconds % 3600) / 60

	load1, load5, load15 := LoadSummary()
	si.LoadAvg1 = load1
	si.LoadAvg5 = load5
	si.LoadAvg15 = load15

	si.Hostname, err = os.Hostname()
	return si, err
}
