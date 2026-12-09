package syslog

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nxadm/tail"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/ticker"
	"github.com/open-cmi/gobase/initial"
)

// RFC3164 syslog line pattern: "Nov 22 13:15:34 hostname process[1234]: message"
var rfc3164Regex = regexp.MustCompile(`^([A-Z][a-z]{2}\s+\d+\s+\d{2}:\d{2}:\d{2})\s+(\S+)\s+([^\s\[:]+)(?:\[(\d+)\])?:\s*(.*)$`)

// ParseLine parses a standard RFC3164 syslog line into Model
func ParseLine(line string) (*Model, bool) {
	matches := rfc3164Regex.FindStringSubmatch(strings.TrimSpace(line))
	if len(matches) != 6 {
		return nil, false
	}

	now := time.Now()
	// RFC3164 timestamp lacks year; attach current year and parse in local timezone
	tsStr := fmt.Sprintf("%d %s", now.Year(), matches[1])
	parsedTime, err := time.ParseInLocation("2006 Jan _2 15:04:05", tsStr, time.Local)
	if err != nil {
		parsedTime = now
	}

	pid := 0
	if matches[4] != "" {
		pid, _ = strconv.Atoi(matches[4])
	}

	return &Model{
		ID:        uuid.New().String(),
		LogTime:   parsedTime.Unix(),
		Hostname:  matches[2],
		Process:   matches[3],
		PID:       pid,
		Message:   matches[5],
		CreatedAt: now.Unix(),
	}, true
}

func watchFile(filePath string) {
	allowed := make(map[string]struct{}, len(gConf.Processes))
	for _, p := range gConf.Processes {
		if p != "" {
			allowed[p] = struct{}{}
		}
	}

	for {
		t, err := tail.TailFile(filePath, tail.Config{
			Follow:    true,
			ReOpen:    true,
			MustExist: true,
			Location:  &tail.SeekInfo{Offset: 0, Whence: io.SeekEnd},
			Logger:    tail.DiscardingLogger,
		})
		if err != nil {
			logger.Errorf("tail syslog file %s failed: %s\n", filePath, err.Error())
			time.Sleep(5 * time.Second)
			continue
		}

		for line := range t.Lines {
			if line.Err != nil {
				logger.Debugf("tail syslog line error: %s\n", line.Err.Error())
				continue
			}
			m, ok := ParseLine(line.Text)
			if !ok {
				continue
			}
			if len(allowed) > 0 {
				if _, exists := allowed[m.Process]; !exists {
					continue
				}
			}
			if err := m.Save(); err != nil {
				logger.Errorf("save syslog record failed: %s\n", err.Error())
			}
		}

		_ = t.Wait()
		t.Cleanup()
		time.Sleep(5 * time.Second)
	}
}

var defaultSyslogFiles = []string{
	"/var/log/syslog",
	"/var/log/messages",
}

func resolveSyslogFile() string {
	if gConf.FilePath != "" {
		if _, err := os.Stat(gConf.FilePath); err == nil {
			return gConf.FilePath
		}
		return ""
	}

	for _, path := range defaultSyslogFiles {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func watchSyslog() {
	if WatchJournal() {
		return
	}

	if filePath := resolveSyslogFile(); filePath != "" {
		watchFile(filePath)
		return
	}

	logger.Warnf("neither systemd journal nor syslog file found, skip syslog watcher\n")
}

// Init starts the background syslog watcher on service startup
func Init() error {
	go watchSyslog()
	return nil
}

func init() {
	initial.Register("syslog", initial.PhaseDefault, Init)

	// Clean expired syslog daily at 02:00:00
	ticker.Register("syslog-clean-ticker", "0 0 2 * * *", func(name string, data interface{}) {
		keepDays := gConf.KeepDays
		if keepDays <= 0 {
			keepDays = 30
		}
		_ = CleanExpired(keepDays)
	}, nil)
}
