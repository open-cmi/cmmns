package network

import (
	"bufio"
	"encoding/binary"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
)

func GetDefaultGateway() net.IP {
	f, err := os.Open("/proc/net/route")
	if err != nil {
		return net.IPv4(0, 0, 0, 0)
	}
	defer f.Close()
	return parseProcNetRoute(f)
}

func parseProcNetRoute(r io.Reader) net.IP {
	scanner := bufio.NewScanner(r)
	// Skip header line.
	if !scanner.Scan() {
		return net.IPv4(0, 0, 0, 0)
	}
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		if fields[1] != "00000000" {
			continue
		}
		flags, err := strconv.ParseUint(fields[3], 16, 32)
		if err != nil || (flags&0x3) != 0x3 {
			continue
		}
		gw, err := strconv.ParseUint(fields[2], 16, 32)
		if err != nil {
			continue
		}
		ip := make(net.IP, 4)
		binary.NativeEndian.PutUint32(ip, uint32(gw))
		return ip
	}
	return net.IPv4(0, 0, 0, 0)
}
