package syslog

// Init starts the background syslog watcher on service startup
func Init() error {
	go WatchJournal()
	return nil
}
