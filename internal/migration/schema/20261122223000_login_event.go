package schema

import (
	"github.com/jmoiron/sqlx"
	"github.com/open-cmi/gobase/essential/sqldb"
)

// LoginEventInstance migrate
type LoginEventInstance struct{}

// Up up migrate
func (mi LoginEventInstance) Up(db *sqlx.DB) error {
	sqlClause := `
		CREATE TABLE IF NOT EXISTS login_event (
			id VARCHAR(64) NOT NULL PRIMARY KEY,
			timestamp INTEGER NOT NULL,
			login_type VARCHAR(16) NOT NULL DEFAULT 'ssh',
			username VARCHAR(64) NOT NULL DEFAULT '',
			rhost VARCHAR(64) NOT NULL DEFAULT '',
			port INTEGER NOT NULL DEFAULT 0,
			status VARCHAR(16) NOT NULL DEFAULT '',
			auth_type VARCHAR(32) NOT NULL DEFAULT '',
			is_invalid INTEGER NOT NULL DEFAULT 0,
			fail_reason VARCHAR(128) NOT NULL DEFAULT '',
			user_agent VARCHAR(256) NOT NULL DEFAULT ''
		);
		CREATE INDEX IF NOT EXISTS idx_login_event_timestamp ON login_event(timestamp);
		CREATE INDEX IF NOT EXISTS idx_login_event_login_type ON login_event(login_type);
		CREATE INDEX IF NOT EXISTS idx_login_event_rhost ON login_event(rhost);
		CREATE INDEX IF NOT EXISTS idx_login_event_status ON login_event(status);
		CREATE INDEX IF NOT EXISTS idx_login_event_username ON login_event(username);
	`
	_, err := db.Exec(sqlClause)
	return err
}

// Down down migrate
func (mi LoginEventInstance) Down(db *sqlx.DB) error {
	sqlClause := `DROP TABLE IF EXISTS login_event`
	_, err := db.Exec(sqlClause)
	return err
}

func init() {
	sqldb.RegisterSchema(&sqldb.SeqInfo{
		Seq:         "20261122223000",
		Description: "login_event",
		Ext:         "go",
		Instance:    LoginEventInstance{},
		Ignore:      false,
	})
}
