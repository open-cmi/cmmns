package schema

import (
	"github.com/jmoiron/sqlx"
	"github.com/open-cmi/gobase/essential/migrate"
)

// APITokenInstance migrate
type APITokenInstance struct{}

// Up up migrate
func (mi APITokenInstance) Up(db *sqlx.DB) error {
	sqlClause := `
		CREATE TABLE IF NOT EXISTS api_token (
			id varchar(64) NOT NULL PRIMARY KEY,
			name varchar(256) NOT NULL,
			token_hash varchar(64) NOT NULL UNIQUE,
			token_prefix varchar(32) NOT NULL DEFAULT '',
			user_id varchar(64) NOT NULL DEFAULT '',
			username varchar(128) NOT NULL DEFAULT '',
			expire_time bigint NOT NULL DEFAULT 0,
			created_time bigint NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_api_token_user_id ON api_token(user_id);
	`
	_, err := db.Exec(sqlClause)
	return err
}

// Down down migrate
func (mi APITokenInstance) Down(db *sqlx.DB) error {
	sqlClause := `DROP TABLE IF EXISTS api_token`
	_, err := db.Exec(sqlClause)
	return err
}

func init() {
	migrate.RegisterSchema(&migrate.SeqInfo{
		Seq:         "20261204073000",
		Description: "api_token",
		Ext:         "go",
		Instance:    APITokenInstance{},
	})
}
