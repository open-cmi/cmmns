package token

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/sqldb"
	"github.com/open-cmi/gobase/pkg/sqlhelper"
)

var getDBFunc = sqldb.GetDB

type APIToken struct {
	ID          string `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	TokenHash   string `json:"-" db:"token_hash"`
	TokenPrefix string `json:"token_prefix" db:"token_prefix"`
	UserID      string `json:"user_id" db:"user_id"`
	Username    string `json:"username" db:"username"`
	ExpireTime  int64  `json:"expire_time" db:"expire_time"`
	CreatedTime int64  `json:"created_time" db:"created_time"`
	isNew       bool
}

func NewAPIToken() *APIToken {
	return &APIToken{
		ID:          uuid.New().String(),
		CreatedTime: time.Now().Unix(),
		isNew:       true,
	}
}

func (t *APIToken) Save() error {
	db := getDBFunc()
	if db == nil {
		return errors.New("database not initialized")
	}

	if t.isNew {
		columns := sqlhelper.ExtractDBColumns(*t, []string{})
		values := sqlhelper.GetNamedInsertValuesClauses(columns)

		insertClause := fmt.Sprintf("insert into api_token(%s) values(%s)",
			strings.Join(columns, ","), values)

		if _, err := db.NamedExec(insertClause, t); err != nil {
			logger.Errorf("create api_token failed: %s\n", err.Error())
			return errors.New("create api token failed")
		}
		t.isNew = false
		return nil
	}

	columns := sqlhelper.ExtractDBColumns(*t, []string{"id", "created_time"})
	setClauses := sqlhelper.GetNamedUpdateSetClauses(columns)
	updateClause := fmt.Sprintf("update api_token set %s where id=:id", setClauses)
	if _, err := db.NamedExec(updateClause, t); err != nil {
		logger.Errorf("update api_token failed: %s\n", err.Error())
		return errors.New("update api token failed")
	}
	return nil
}

func (t *APIToken) Remove() error {
	db := getDBFunc()
	if db == nil {
		return errors.New("database not initialized")
	}

	if _, err := db.Exec("delete from api_token where id=$1", t.ID); err != nil {
		logger.Errorf("remove api_token failed: %s\n", err.Error())
		return errors.New("delete api token failed")
	}
	return nil
}

func GetByID(id string) *APIToken {
	db := getDBFunc()
	if db == nil {
		return nil
	}

	var mdl APIToken
	err := db.QueryRowx("select * from api_token where id=$1", id).StructScan(&mdl)
	if err != nil {
		return nil
	}
	return &mdl
}

func GetByHash(hash string) *APIToken {
	db := getDBFunc()
	if db == nil {
		return nil
	}

	var mdl APIToken
	err := db.QueryRowx("select * from api_token where token_hash=$1", hash).StructScan(&mdl)
	if err != nil {
		return nil
	}
	return &mdl
}
