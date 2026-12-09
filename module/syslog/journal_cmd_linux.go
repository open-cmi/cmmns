//go:build linux && !sdjournal

package syslog

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/open-cmi/gobase/essential/logger"
)

var priorityLevelMap = map[string]string{
	"0": "emerg",
	"1": "alert",
	"2": "crit",
	"3": "err",
	"4": "warning",
	"5": "notice",
	"6": "info",
	"7": "debug",
}

// parseJournalJSONLine parses a single journalctl JSON output line into a Model and its cursor.
func parseJournalJSONLine(line []byte) (string, *Model, bool) {
	var entry map[string]interface{}
	if err := json.Unmarshal(line, &entry); err != nil {
		return "", nil, false
	}

	cursor, _ := entry["__CURSOR"].(string)

	proc, _ := entry["SYSLOG_IDENTIFIER"].(string)
	if proc == "" {
		proc, _ = entry["_COMM"].(string)
	}

	msg, _ := entry["MESSAGE"].(string)
	if msg == "" {
		return cursor, nil, false
	}

	hostname, _ := entry["_HOSTNAME"].(string)
	pidStr, _ := entry["_PID"].(string)
	pid, _ := strconv.Atoi(pidStr)

	prioStr, _ := entry["PRIORITY"].(string)
	level := priorityLevelMap[prioStr]

	now := time.Now().Unix()
	logTime := now
	if tsStr, ok := entry["__REALTIME_TIMESTAMP"].(string); ok {
		if usec, err := strconv.ParseInt(tsStr, 10, 64); err == nil {
			logTime = usec / 1_000_000
		}
	}

	m := &Model{
		ID:        uuid.New().String(),
		LogTime:   logTime,
		Process:   proc,
		PID:       pid,
		Hostname:  hostname,
		Level:     level,
		Message:   msg,
		CreatedAt: now,
	}
	return cursor, m, true
}

func hasSystemdJournal() bool {
	if _, err := exec.LookPath("journalctl"); err != nil {
		return false
	}

	for _, path := range []string{"/run/log/journal", "/var/log/journal", "/run/systemd/journal/socket"} {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

// WatchJournal streams new systemd journal entries via journalctl and saves them to DB.
func WatchJournal() bool {
	if !hasSystemdJournal() {
		logger.Debugf("systemd journal not available, skip journalctl watcher\n")
		return false
	}

	args := []string{"-f", "-n", "0", "-o", "json", "--no-pager"}
	for _, proc := range gConf.Processes {
		if proc != "" {
			args = append(args, "-t", proc)
		}
	}

	for {
		cmd := exec.Command("journalctl", args...)
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			logger.Errorf("journalctl stdout pipe failed: %s\n", err.Error())
			time.Sleep(5 * time.Second)
			continue
		}
		if err := cmd.Start(); err != nil {
			logger.Errorf("start journalctl failed: %s\n", err.Error())
			time.Sleep(5 * time.Second)
			continue
		}

		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			_, m, ok := parseJournalJSONLine(scanner.Bytes())
			if !ok {
				continue
			}
			if err := m.Save(); err != nil {
				logger.Errorf("save journalctl syslog record failed: %s\n", err.Error())
			}
		}

		if err := scanner.Err(); err != nil {
			logger.Errorf("journalctl scanner error: %s\n", err.Error())
		}
		if err := cmd.Wait(); err != nil {
			logger.Errorf("journalctl exited with error: %s\n", err.Error())
		}
		time.Sleep(5 * time.Second)
	}
}
