package upgrade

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
	return nil
}

func init() {
	migrate.RegisterUpgrade(&migrate.SeqInfo{
		Seq:         "20261204143600",
		Description: "drop_token_record",
		Ext:         "go",
		Instance:    DropTokenRecordInstance{},
	})
}
