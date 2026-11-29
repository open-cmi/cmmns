package time

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/pkg/svcmgr"
)

func detectNTPService(mgr svcmgr.Manager) string {
	if gConf.Manage != "" {
		return gConf.Manage
	}

	candidates := []string{"chronyd", "systemd-timesyncd", "ntpd", "ntp"}
	for _, svc := range candidates {
		if running, err := mgr.IsRunning(svc); err == nil && running {
			return svc
		}
	}

	if _, err := os.Stat("/etc/chrony.conf"); err == nil {
		return "chronyd"
	}
	if _, err := os.Stat("/etc/chrony/chrony.conf"); err == nil {
		return "chronyd"
	}
	if _, err := os.Stat("/etc/systemd/timesyncd.conf"); err == nil {
		return "systemd-timesyncd"
	}
	if _, err := os.Stat("/etc/ntp.conf"); err == nil {
		return "ntpd"
	}
	return "systemd-timesyncd"
}

func writeNTPDropIn(svc string, server string) error {
	switch svc {
	case "systemd-timesyncd":
		dir := "/etc/systemd/timesyncd.conf.d"
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		content := fmt.Sprintf("[Time]\nNTP=%s\n", server)
		return os.WriteFile(filepath.Join(dir, "eyas.conf"), []byte(content), 0644)
	case "chronyd":
		dir := "/etc/chrony.d"
		if _, err := os.Stat("/etc/chrony/chrony.d"); err == nil {
			dir = "/etc/chrony/chrony.d"
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		content := fmt.Sprintf("server %s iburst\n", server)
		return os.WriteFile(filepath.Join(dir, "eyas.conf"), []byte(content), 0644)
	case "ntpd", "ntp":
		content := fmt.Sprintf("%s\n", server)
		return os.WriteFile("/etc/ntp/step-tickers", []byte(content), 0644)
	default:
		return fmt.Errorf("unsupported ntp service: %s", svc)
	}
}

func ApplyNTPServer(server string) error {
	if server == "" {
		return errors.New(i18n.Sprintf("ntp server should not be empty"))
	}

	mgr, err := svcmgr.New("auto")
	if err != nil {
		return err
	}
	svc := detectNTPService(mgr)
	if err := writeNTPDropIn(svc, server); err != nil {
		return err
	}
	return mgr.Restart(svc)
}

func SetTimeSetting(req *SettingRequest) error {
	mgr, err := svcmgr.New("auto")
	if err != nil {
		return err
	}
	svc := detectNTPService(mgr)

	if req.AutoAdjust {
		if err := ApplyNTPServer(req.NtpServer); err != nil {
			return err
		}
		if err := mgr.Enable(svc); err != nil {
			return err
		}
		if err := mgr.Start(svc); err != nil {
			return err
		}
	} else {
		if err := mgr.Stop(svc); err != nil {
			return err
		}
		if err := mgr.Disable(svc); err != nil {
			return err
		}
	}

	if err := ApplyTimeZone(req.TimeZone); err != nil {
		return err
	}

	return nil
}

func readNTPServerFromDropIn(svc string) string {
	switch svc {
	case "systemd-timesyncd":
		data, err := os.ReadFile("/etc/systemd/timesyncd.conf.d/eyas.conf")
		if err != nil {
			return ""
		}
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "NTP=") {
				return strings.TrimSpace(strings.TrimPrefix(trimmed, "NTP="))
			}
		}
	case "chronyd":
		for _, p := range []string{"/etc/chrony.d/eyas.conf", "/etc/chrony/chrony.d/eyas.conf"} {
			if data, err := os.ReadFile(p); err == nil {
				for _, line := range strings.Split(string(data), "\n") {
					fields := strings.Fields(strings.TrimSpace(line))
					if len(fields) >= 2 && fields[0] == "server" {
						return fields[1]
					}
				}
			}
		}
	case "ntpd", "ntp":
		if data, err := os.ReadFile("/etc/ntp/step-tickers"); err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				if s := strings.TrimSpace(line); s != "" && !strings.HasPrefix(s, "#") {
					return s
				}
			}
		}
	}
	return ""
}

func GetTimeSetting() *SettingRequest {
	res := &SettingRequest{
		TimeZone: GetCurrentTimeZone(),
	}
	if mgr, err := svcmgr.New("auto"); err == nil {
		svc := detectNTPService(mgr)
		res.AutoAdjust, _ = mgr.IsRunning(svc)
		res.NtpServer = readNTPServerFromDropIn(svc)
	}
	return res
}
