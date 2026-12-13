package nginx

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/pkg/svcmgr"
)

func reloadNginx() error {
	mgr, err := svcmgr.New("auto")
	if err != nil {
		return err
	}
	return mgr.Reload("nginx")
}

func ValidateIPOrCIDR(addr string) error {
	if net.ParseIP(addr) != nil {
		return nil
	}
	if _, _, err := net.ParseCIDR(addr); err == nil {
		return nil
	}
	return fmt.Errorf("invalid ip or cidr: %s", addr)
}

// ApplyAccessControl writes gConf.WacConf and reloads nginx.
func ApplyAccessControl(enable bool, mode string, addresses []string) error {
	if gConf.WacConf == "" {
		logger.Infof("nginx wac_conf is not set, skip applying access control\n")
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(gConf.WacConf), 0755); err != nil {
		return err
	}
	confPath := gConf.WacConf

	var sb strings.Builder
	if enable {
		validAddrs := make([]string, 0, len(addresses))
		for _, raw := range addresses {
			addr := strings.TrimSpace(raw)
			if addr == "" {
				continue
			}
			if err := ValidateIPOrCIDR(addr); err != nil {
				return err
			}
			validAddrs = append(validAddrs, addr)
		}

		if mode == "whitelist" {
			if len(validAddrs) == 0 {
				return fmt.Errorf("whitelist cannot be empty")
			}
			for _, addr := range validAddrs {
				sb.WriteString(fmt.Sprintf("allow %s;\n", addr))
			}
			sb.WriteString("deny all;\n")
		} else {
			for _, addr := range validAddrs {
				sb.WriteString(fmt.Sprintf("deny %s;\n", addr))
			}
			sb.WriteString("allow all;\n")
		}
	}

	prevContent, readErr := os.ReadFile(confPath)
	hadPrev := readErr == nil

	if err := os.WriteFile(confPath, []byte(sb.String()), 0644); err != nil {
		logger.Errorf("write %s failed: %s\n", confPath, err.Error())
		return err
	}

	if err := reloadNginx(); err != nil {
		if hadPrev {
			if restoreErr := os.WriteFile(confPath, prevContent, 0644); restoreErr != nil {
				logger.Errorf("restore %s failed: %s\n", confPath, restoreErr.Error())
			}
		} else if os.IsNotExist(readErr) {
			if removeErr := os.Remove(confPath); removeErr != nil && !os.IsNotExist(removeErr) {
				logger.Errorf("remove %s failed: %s\n", confPath, removeErr.Error())
			}
		}
		return err
	}
	return nil
}

func ApplyServerSetting(s *ServerSetting) error {
	_, err := os.Stat(gConf.ServerConf)
	if err != nil {
		logger.Errorf("nginx server_conf is not set, please set it in config file first\n")
		return errors.New(i18n.Sprintf("nginx conf not found"))
	}

	nginxConf := gConf.ServerConf
	rf, err := os.Open(nginxConf)
	if err != nil {
		logger.Errorf("open %s failed\n", nginxConf)
		return errors.New(i18n.Sprintf("open nginx conf failed"))
	}

	defer rf.Close()
	content, err := io.ReadAll(rf)
	if err != nil {
		logger.Errorf("read %s failed\n", nginxConf)
		return err
	}

	defaultSuffix := ""
	if s.DefaultServer {
		defaultSuffix = " default_server"
	}

	lines := strings.Split(string(content), "\n")
	newLines := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "listen ") {
			prefix := ""
			if strings.Contains(trimmed, "[::]:") {
				prefix = "[::]:"
			}
			if strings.Contains(trimmed, "ssl") {
				line = fmt.Sprintf("    listen %s%d ssl%s;", prefix, s.HTTPSPort, defaultSuffix)
			} else {
				line = fmt.Sprintf("    listen %s%d%s;", prefix, s.HTTPPort, defaultSuffix)
			}
		} else if s.ServerName != "" && strings.HasPrefix(trimmed, "server_name ") {
			line = fmt.Sprintf("    server_name %s;", s.ServerName)
		} else if strings.HasPrefix(trimmed, "return 301 https://") {
			if s.HTTPSPort == 443 {
				line = "    return 301 https://$host$request_uri;"
			} else {
				line = fmt.Sprintf("    return 301 https://$host:%d$request_uri;", s.HTTPSPort)
			}
		}
		newLines = append(newLines, line)
	}

	newContent := strings.Join(newLines, "\n")
	if err := os.WriteFile(nginxConf, []byte(newContent), 0644); err != nil {
		logger.Errorf("write %s failed\n", nginxConf)
		return err
	}
	return reloadNginx()
}

func ApplySSLCert(certData, keyData []byte) error {
	if gConf.ServerConf == "" {
		logger.Errorf("nginx server conf is not set, please set it in config file first\n")
		return nil
	}

	content, err := os.ReadFile(gConf.ServerConf)
	if err != nil {
		return err
	}

	var certFile string
	var keyFile string

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "ssl_certificate ") {
			certLine := strings.TrimPrefix(trimmed, "ssl_certificate ")
			certLine = strings.TrimSuffix(certLine, ";")
			certFile = strings.TrimSpace(certLine)
		} else if strings.HasPrefix(trimmed, "ssl_certificate_key ") {
			keyLine := strings.TrimPrefix(trimmed, "ssl_certificate_key ")
			keyLine = strings.TrimSuffix(keyLine, ";")
			keyFile = strings.TrimSpace(keyLine)
		}
	}

	if certFile != "" {
		if err := os.WriteFile(certFile, certData, 0644); err != nil {
			return err
		}
	}
	if keyFile != "" {
		if err := os.WriteFile(keyFile, keyData, 0600); err != nil {
			return err
		}
	}

	return reloadNginx()
}

func GetServerSetting() (*ServerSetting, error) {
	var s ServerSetting
	if gConf.ServerConf == "" {
		logger.Errorf("nginx server_conf is not set, please set it in config file first\n")
		return &s, fmt.Errorf("nginx server_conf is not set")
	}
	nginxConf := gConf.ServerConf
	rf, err := os.Open(nginxConf)
	if err != nil {
		logger.Errorf("open %s failed\n", nginxConf)
		return &s, err
	}
	defer rf.Close()
	content, err := io.ReadAll(rf)
	if err != nil {
		logger.Errorf("read %s failed\n", nginxConf)
		return &s, err
	}

	var httpPort, httpsPort int
	var serverName string
	var defaultServer bool
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "listen ") {
			fields := strings.Fields(strings.TrimSuffix(trimmed, ";"))
			if len(fields) >= 2 {
				portStr := fields[1]
				if idx := strings.LastIndex(portStr, ":"); idx != -1 {
					portStr = portStr[idx+1:]
				}
				if port, err := strconv.Atoi(portStr); err == nil {
					if strings.Contains(trimmed, "ssl") {
						httpsPort = port
					} else {
						httpPort = port
					}
				}
			}
			if strings.Contains(trimmed, "default_server") {
				defaultServer = true
			}
		} else if strings.HasPrefix(trimmed, "server_name ") {
			val := strings.TrimSpace(strings.TrimPrefix(strings.TrimSuffix(trimmed, ";"), "server_name "))
			serverName = val
		}
	}
	s.HTTPPort = httpPort
	s.HTTPSPort = httpsPort
	s.ServerName = serverName
	s.DefaultServer = defaultServer
	return &s, nil
}
