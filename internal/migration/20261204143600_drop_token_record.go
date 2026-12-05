package migration

import (
	"github.com/jmoiron/sqlx"
	"github.com/open-cmi/gobase/essential/migrate"
)

// DropTokenRecordInstance migrate
type DropTokenRecordInstance struct{}

// Up up migrate
func (mi DropTokenRecordInstance) Up(db *sqlx.DB) error {
	_, err := db.Exec(`DROP TABLE IF EXISTS token_record`)
	return err
}

// Down down migrate
func (mi DropTokenRecordInstance) Down(db *sqlx.DB) error {
	sqlClause := `
		CREATE TABLE IF NOT EXISTS token_record (
			name varchar(256) NOT NULL PRIMARY KEY,
			token varchar(512) not NULL UNIQUE,
			expire_day integer NOT NULL DEFAULT 30,
			created_time integer NOT NULL default 0
		)
	`
	_, err := db.Exec(sqlClause)
	return err
}

func init() {
	migrate.Register(&migrate.SeqInfo{
		Seq:         "20261204143600",
		Description: "drop_token_record",
		Ext:         "go",
		Instance:    DropTokenRecordInstance{},
	})
}
