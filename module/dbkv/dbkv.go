package dbkv

import (
	"database/sql"
	"errors"

	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/sqldb"
)

func Set(key string, value string) error {
	db := sqldb.GetDB()
	if db == nil {
		return errors.New("database not initialized")
	}

	sqlStatement := db.Rebind(`
		INSERT INTO k_v_table (key, value)
		VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE
		SET value = EXCLUDED.value;
	`)

	_, err := db.Exec(sqlStatement, key, value)
	if err != nil {
		logger.Errorf("dbkv: failed to set key %s: %s", key, err.Error())
		return err
	}

	return nil
}

func Get(key string) (string, bool) {
	db := sqldb.GetDB()
	if db == nil {
		return "", false
	}

	var value string
	queryClause := `SELECT value FROM k_v_table WHERE key=$1`
	err := db.Get(&value, queryClause, key)
	if err != nil {
		if err != sql.ErrNoRows {
			logger.Errorf("Get key %s failed: %s\n", key, err.Error())
		}
		return "", false
	}

	return value, true
}
