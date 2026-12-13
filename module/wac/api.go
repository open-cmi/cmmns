package wac

import (
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/logger"

	"github.com/open-cmi/cmmns/module/infra/nginx"
	"github.com/open-cmi/cmmns/module/wac/blacklist"
	"github.com/open-cmi/cmmns/module/wac/whitelist"
)

func ipMatchesRule(ip net.IP, rule string) bool {
	rule = strings.TrimSpace(rule)
	if rule == "" || ip == nil {
		return false
	}
	if ruleIP := net.ParseIP(rule); ruleIP != nil {
		return ip.Equal(ruleIP)
	}
	if _, ipNet, err := net.ParseCIDR(rule); err == nil {
		return ipNet.Contains(ip)
	}
	return false
}

func ipMatchesAny(clientIP string, rules []string) bool {
	ip := net.ParseIP(strings.TrimSpace(clientIP))
	if ip == nil {
		return false
	}
	for _, rule := range rules {
		if ipMatchesRule(ip, rule) {
			return true
		}
	}
	return false
}

func GetWAC() Model {
	m := Get()
	if m == nil {
		m = New()
		m.Mode = "blacklist"
	}
	return *m
}

func SetWAC(req *SetRequest, clientIP string) error {
	if req.Enable && req.Mode != "whitelist" && req.Mode != "blacklist" {
		return fmt.Errorf("invalid mode: %s", req.Mode)
	}

	m := Get()
	if m == nil {
		m = New()
	}

	m.Enable = req.Enable
	m.Mode = req.Mode

	var addrs []string
	if req.Enable {
		if m.Mode == "whitelist" {
			wlists, err := whitelist.ListAll()
			if err != nil {
				return err
			}
			for _, w := range wlists {
				addrs = append(addrs, w.Address)
			}
			if len(addrs) == 0 {
				return errors.New("whitelist must contains one address at least")
			}
			if net.ParseIP(strings.TrimSpace(clientIP)) != nil && !ipMatchesAny(clientIP, addrs) {
				return fmt.Errorf("current client ip %s is not in whitelist", clientIP)
			}
		} else {
			lists, err := blacklist.ListAll()
			if err != nil {
				return err
			}
			for _, b := range lists {
				addrs = append(addrs, b.Address)
			}
			if len(addrs) == 0 {
				return errors.New("blacklist must contains one address at least")
			}
			if net.ParseIP(strings.TrimSpace(clientIP)) != nil && ipMatchesAny(clientIP, addrs) {
				return fmt.Errorf("current client ip %s is in blacklist", clientIP)
			}
		}
	}

	// 保存之前先应用nginx配置，nginx应用成功再保存
	if err := nginx.ApplyAccessControl(req.Enable, m.Mode, addrs); err != nil {
		logger.Errorf("wac apply nginx access control failed: %s\n", err.Error())
		return err
	}

	if err := m.Save(); err != nil {
		logger.Errorf("wac save failed: %s\n", err.Error())
		return err
	}

	return nil
}

func AddWhitelist(address string) error {
	address = strings.TrimSpace(address)
	if err := nginx.ValidateIPOrCIDR(address); err != nil {
		return err
	}
	if whitelist.Get(address) != nil {
		return errors.New(i18n.Sprintf("address %s is existing", address))
	}

	state := GetWAC()
	if state.Enable && state.Mode == "whitelist" {
		lists, err := whitelist.ListAll()
		if err != nil {
			return err
		}
		addrs := make([]string, 0, len(lists)+1)
		for _, item := range lists {
			addrs = append(addrs, item.Address)
		}
		addrs = append(addrs, address)
		if err := nginx.ApplyAccessControl(true, "whitelist", addrs); err != nil {
			return err
		}
	}

	return whitelist.AddWhitelist(address)
}

func DelWhitelist(address string, clientIP string) error {
	address = strings.TrimSpace(address)
	if whitelist.Get(address) == nil {
		return errors.New("address is not existing")
	}

	state := GetWAC()
	if state.Enable && state.Mode == "whitelist" {
		lists, err := whitelist.ListAll()
		if err != nil {
			return err
		}
		remaining := make([]string, 0, len(lists))
		for _, item := range lists {
			if item.Address != address {
				remaining = append(remaining, item.Address)
			}
		}
		if len(remaining) == 0 {
			return errors.New("whitelist cannot be empty")
		}
		if net.ParseIP(strings.TrimSpace(clientIP)) != nil && !ipMatchesAny(clientIP, remaining) {
			return fmt.Errorf("current client ip %s would be locked out of whitelist", clientIP)
		}
		if err := nginx.ApplyAccessControl(true, "whitelist", remaining); err != nil {
			return err
		}
	}

	return whitelist.DelWhitelist(address)
}

func AddBlacklist(address string, clientIP string) error {
	address = strings.TrimSpace(address)
	if err := nginx.ValidateIPOrCIDR(address); err != nil {
		return err
	}
	if blacklist.Get(address) != nil {
		return errors.New(i18n.Sprintf("address %s is existing", address))
	}

	state := GetWAC()
	if state.Enable && state.Mode == "blacklist" {
		if ip := net.ParseIP(strings.TrimSpace(clientIP)); ip != nil && ipMatchesRule(ip, address) {
			return fmt.Errorf("cannot add current client ip %s to blacklist", clientIP)
		}
		lists, err := blacklist.ListAll()
		if err != nil {
			return err
		}
		addrs := make([]string, 0, len(lists)+1)
		for _, item := range lists {
			addrs = append(addrs, item.Address)
		}
		addrs = append(addrs, address)
		if err := nginx.ApplyAccessControl(true, "blacklist", addrs); err != nil {
			return err
		}
	}

	return blacklist.AddBlacklist(address)
}

func DelBlacklist(address string) error {
	address = strings.TrimSpace(address)
	if blacklist.Get(address) == nil {
		return errors.New("address is not existing")
	}

	state := GetWAC()
	if state.Enable && state.Mode == "blacklist" {
		lists, err := blacklist.ListAll()
		if err != nil {
			return err
		}
		remaining := make([]string, 0, len(lists))
		for _, item := range lists {
			if item.Address != address {
				remaining = append(remaining, item.Address)
			}
		}
		if err := nginx.ApplyAccessControl(true, "blacklist", remaining); err != nil {
			return err
		}
	}

	return blacklist.DelBlacklist(address)
}
