package whitelist

import (
	"errors"
	"strings"
	"time"

	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/sqldb"
	"github.com/open-cmi/gobase/pkg/ginparam"
	"github.com/open-cmi/gobase/pkg/sqlhelper"
)

func AddWhitelist(address string) error {
	address = strings.TrimSpace(address)
	blk := Get(address)
	if blk != nil {
		return errors.New(i18n.Sprintf("address %s is existing", address))
	}

	blk = New()
	blk.Address = address
	blk.Timestamp = time.Now().Unix()
	return blk.Save()
}

func DelWhitelist(address string) error {
	address = strings.TrimSpace(address)
	blk := Get(address)
	if blk == nil {
		return errors.New("address is not existing")
	}
	return blk.Remove()
}

func QueryList(query *ginparam.ListOption) (int, []Whitelist, error) {
	db := sqldb.GetDB()

	var users []Whitelist = []Whitelist{}
	countClause := "select count(*) from wac_whitelist"
	row := db.QueryRow(countClause)

	var count int
	err := row.Scan(&count)
	if err != nil {
		logger.Errorf("wac_whitelist list count failed, %s\n", err.Error())
		return 0, users, errors.New("list count failed")
	}

	queryClause := `select * from wac_whitelist`
	finalClause := sqlhelper.BuildFinalClause(query, []string{"timestamp"})
	queryClause += finalClause
	rows, err := db.Queryx(queryClause)
	if err != nil {
		// 没有的话，也不需要报错
		return count, users, nil
	}
	defer rows.Close()
	for rows.Next() {
		var item Whitelist
		err := rows.StructScan(&item)
		if err != nil {
			logger.Errorf("whitelist struct scan failed %s\n", err.Error())
			break
		}

		users = append(users, item)
	}
	return count, users, err
}

func ListAll() ([]Whitelist, error) {
	db := sqldb.GetDB()

	var users []Whitelist = []Whitelist{}

	queryClause := `select * from wac_whitelist`
	rows, err := db.Queryx(queryClause)
	if err != nil {
		// 没有的话，也不需要报错
		return users, nil
	}
	defer rows.Close()
	for rows.Next() {
		var item Whitelist
		err := rows.StructScan(&item)
		if err != nil {
			logger.Errorf("whitelist struct scan failed %s\n", err.Error())
			break
		}

		users = append(users, item)
	}
	return users, err
}
