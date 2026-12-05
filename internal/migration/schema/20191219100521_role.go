package schema

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/open-cmi/gobase/essential/migrate"
)

// RBACInstance migrate
type RoleInstance struct {
}

// SyncData sync data
func (mi RoleInstance) SyncData(db *sqlx.DB) error {
	id := uuid.New().String()

	now := time.Now().Unix()
	// 添加admin用户
	dbsql := fmt.Sprintf(`
		INSERT INTO roles (id, name, created_time, updated_time, description, preset) 
			values ('%s', 'admin', %d, %d, 'administrators', true);`, id, now, now)
	_, err := db.Exec(dbsql)
	if err != nil {
		return err
	}
	return nil
}

// Up up migrate
func (mi RoleInstance) Up(db *sqlx.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS roles (
		id char(36) primary key,
		name varchar(32) NOT NULL UNIQUE,
		created_time integer NOT NULL default 0,
		updated_time integer NOT NULL default 0,
		description text NOT NULL DEFAULT '',
		preset boolean NOT NULL DEFAULT false
      );
	`)
	if err == nil {
		err = mi.SyncData(db)
	}

	if err != nil {
		return err
	}

	return nil
}

// Down down migrate
func (mi RoleInstance) Down(db *sqlx.DB) error {

	_, err := db.Exec(`
		DROP TABLE IF EXISTS roles;
	`)

	return err
}

func init() {
	migrate.RegisterSchema(&migrate.SeqInfo{
		Seq:         "20191219100521",
		Description: "role",
		Ext:         "go",
		Instance:    RoleInstance{},
	})
}
