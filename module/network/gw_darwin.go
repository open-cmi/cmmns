package network

import (
	"bufio"
	"bytes"
	"net"
	"os/exec"
	"strings"
)

func GetDefaultGateway() net.IP {
	output, err := exec.Command("route", "-n", "get", "default").Output()
	if err != nil {
		return net.IPv4(0, 0, 0, 0)
	}
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "gateway:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "gateway:"))
			if ip := net.ParseIP(val); ip != nil {
				if ip4 := ip.To4(); ip4 != nil {
					return ip4
				}
				return ip
			}
		}
	}
	return net.IPv4(0, 0, 0, 0)
}
