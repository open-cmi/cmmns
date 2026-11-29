package ssh

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/open-cmi/cmmns/pkg/shell"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/pkg/svcmgr"
)

type SSHServiceModel struct {
	Port   int  `json:"port"`
	Enable bool `json:"enable"`
}

type SetSSHServiceRequest struct {
	Port   int  `json:"port"`
	Enable bool `json:"enable"`
}

func readSSHPortFromConfig() (int, error) {
	if gConf.Conf == "" {
		return 0, fmt.Errorf("ssh conf is not set")
	}
	data, err := os.ReadFile(gConf.Conf)
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) >= 2 && fields[0] == "Port" {
			port, err := strconv.Atoi(fields[1])
			if err == nil {
				return port, nil
			}
		}
	}
	return 22, nil
}

func SetSSHServiceSetting(req *SetSSHServiceRequest) error {
	if gConf.Conf == "" {
		logger.Infof("ssh conf is not set, skip applying ssh setting\n")
		return fmt.Errorf("sshd config not found")
	}

	if req.Port < 1 || req.Port > 65535 {
		return fmt.Errorf("invalid port")
	}

	currentPort, err := readSSHPortFromConfig()
	if err != nil {
		logger.Errorf("read %s failed: %s\n", gConf.Conf, err.Error())
		return err
	}

	mgr, err := svcmgr.New("auto")
	if err != nil {
		return err
	}
	wasEnabled, _ := mgr.IsRunning("sshd")

	if currentPort != req.Port {
		shell.Execute(fmt.Sprintf(`sed -i 's/#Port /Port /g' %s`, gConf.Conf))
		oldStr := fmt.Sprintf("Port %d", currentPort)
		newStr := fmt.Sprintf("Port %d", req.Port)
		cmd := fmt.Sprintf(`sed -i 's/%s/%s/g' %s`, oldStr, newStr, gConf.Conf)
		if err := shell.Execute(cmd); err != nil {
			return err
		}
	}

	if wasEnabled && req.Enable {
		return mgr.Restart("sshd")
	} else if wasEnabled && !req.Enable {
		return mgr.Stop("sshd")
	} else if !wasEnabled && req.Enable {
		return mgr.Start("sshd")
	}
	return nil
}

func GetSSHServiceSetting() *SSHServiceModel {
	port, err := readSSHPortFromConfig()
	if err != nil {
		logger.Errorf("read %s failed: %s\n", gConf.Conf, err.Error())
		return nil
	}
	enable := false
	if mgr, err := svcmgr.New("auto"); err == nil {
		enable, _ = mgr.IsRunning("sshd")
	}
	return &SSHServiceModel{
		Port:   port,
		Enable: enable,
	}
}
