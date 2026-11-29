package time

import (
	"errors"
	"os"
	"os/exec"
	"strings"

	"github.com/open-cmi/gobase/essential/logger"
)

func GetTimeZoneList() ([]string, error) {
	cmd := exec.Command("timedatectl", "list-timezones")
	out, err := cmd.Output()
	if err != nil {
		logger.Errorf("list timezones failed: %s\n", err.Error())
		return []string{"Asia/Shanghai"}, nil
	}
	arrs := strings.Split(strings.TrimSpace(string(out)), "\n")
	return arrs, nil
}

func ApplyTimeZone(tz string) error {
	cmd := exec.Command("timedatectl", "set-timezone", tz)
	err := cmd.Run()
	if err != nil {
		logger.Errorf("exec timedatectl set-timezone %s failed: %s\n", tz, err.Error())
		return errors.New("set time zone failed")
	}
	return nil
}

func GetCurrentTimeZone() string {
	if out, err := exec.Command("timedatectl", "show", "-p", "Timezone", "--value").Output(); err == nil {
		if tz := strings.TrimSpace(string(out)); tz != "" {
			return tz
		}
	}
	if target, err := os.Readlink("/etc/localtime"); err == nil {
		if idx := strings.Index(target, "zoneinfo/"); idx != -1 {
			return strings.TrimSpace(target[idx+len("zoneinfo/"):])
		}
	}
	if data, err := os.ReadFile("/etc/timezone"); err == nil {
		if tz := strings.TrimSpace(string(data)); tz != "" {
			return tz
		}
	}
	return "Asia/Shanghai"
}
