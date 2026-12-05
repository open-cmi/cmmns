package syslog

import (
	"github.com/open-cmi/gobase/essential/logger"
)

func WatchJournal() bool {
	logger.Warnf("systemd journal watcher is only supported on linux, skip\n")
	return true
}
