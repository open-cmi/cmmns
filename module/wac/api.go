package wac

import (
	"github.com/open-cmi/gobase/essential/logger"

	"github.com/open-cmi/cmmns/module/infra/nginx"
	"github.com/open-cmi/cmmns/module/wac/blacklist"
	"github.com/open-cmi/cmmns/module/wac/whitelist"
)

func GetWAC() Model {
	m := Get()
	if m == nil {
		m = New()
		m.Mode = "blacklist"
	}
	return *m
}

func SetWAC(req *SetRequest) error {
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
		} else {
			lists, err := blacklist.ListAll()
			if err != nil {
				return err
			}
			for _, b := range lists {
				addrs = append(addrs, b.Address)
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
