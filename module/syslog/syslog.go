package syslog

import (
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/sqldb"
	"github.com/open-cmi/gobase/pkg/ginparam"
	"github.com/open-cmi/gobase/pkg/sqlhelper"
)

// Model syslog record
type Model struct {
	ID        string `json:"id" db:"id"`
	LogTime   int64  `json:"log_time" db:"log_time"`
	Process   string `json:"process" db:"process"`
	PID       int    `json:"pid" db:"pid"`
	Hostname  string `json:"hostname" db:"hostname"`
	Level     string `json:"level" db:"level"`
	Message   string `json:"message" db:"message"`
	CreatedAt int64  `json:"created_at" db:"created_at"`
}

// Save inserts a syslog record into database
func (m *Model) Save() error {
	db := sqldb.GetDB()

	columns := sqlhelper.ExtractDBColumns(*m)
	values := sqlhelper.GetNamedInsertValuesClauses(columns)

	insertClause := fmt.Sprintf("insert into syslog(%s) values(%s)",
		strings.Join(columns, ","), values)

	_, err := db.NamedExec(insertClause, m)
	if err != nil {
		logger.Errorf("insert syslog failed: %s\n", err.Error())
	}
	return err
}

// QueryFilter filter options for querying syslog
type QueryFilter struct {
	Process   string
	Processes []string
	Keyword   string
	Level     string
	TimeStart int64
	TimeEnd   int64
}

// QueryList queries syslog records with pagination and filters
func QueryList(p *ginparam.ListOption, filter *QueryFilter) (int, []Model, error) {
	db := sqldb.GetDB()

	var logs []Model = []Model{}
	var conds []string
	var args []interface{}

	if filter.Process != "" {
		conds = append(conds, sqlhelper.LikeExpr("process"))
		args = append(args, sqlhelper.LikeContains(filter.Process))
	}

	if len(filter.Processes) > 0 {
		conds = append(conds, "process in (?)")
		args = append(args, filter.Processes)
	}

	if filter.Keyword != "" {
		conds = append(conds, sqlhelper.LikeExpr("message"))
		args = append(args, sqlhelper.LikeContains(filter.Keyword))
	}

	if filter.Level != "" {
		conds = append(conds, "level = ?")
		args = append(args, filter.Level)
	}

	if filter.TimeStart > 0 && filter.TimeEnd > 0 {
		conds = append(conds, "log_time >= ? and log_time <= ?")
		args = append(args, filter.TimeStart, filter.TimeEnd)
	}

	var whereClause string
	if len(conds) > 0 {
		whereClause = " where " + strings.Join(conds, " and ")
		var err error
		whereClause, args, err = sqlx.In(whereClause, args...)
		if err != nil {
			logger.Errorf("sqlx in clause failed: %s\n", err.Error())
			return 0, logs, nil
		}
	}

	countClause := "select count(*) from syslog" + whereClause
	row := db.QueryRow(db.Rebind(countClause), args...)

	var count int
	if err := row.Scan(&count); err != nil {
		logger.Errorf("get syslog count failed: %s\n", err.Error())
		return 0, logs, nil
	}

	queryClause := "select * from syslog" + whereClause + sqlhelper.BuildFinalClause(p, []string{"log_time", "created_at"})

	rows, err := db.Queryx(db.Rebind(queryClause), args...)
	if err != nil {
		logger.Errorf("syslog queryx failed: %s\n", err.Error())
		return count, logs, nil
	}
	defer rows.Close()

	for rows.Next() {
		var item Model
		if err := rows.StructScan(&item); err != nil {
			logger.Errorf("syslog struct scan failed: %s\n", err.Error())
			break
		}
		logs = append(logs, item)
	}
	return count, logs, nil
}

// CleanExpired deletes syslog records older than keepDays
func CleanExpired(keepDays int) error {
	if keepDays <= 0 {
		return nil
	}
	db := sqldb.GetDB()
	cutoff := time.Now().AddDate(0, 0, -keepDays).Unix()
	_, err := db.Exec(db.Rebind("delete from syslog where created_at < ?"), cutoff)
	if err != nil {
		logger.Errorf("clean expired syslog failed: %s\n", err.Error())
	}
	return err
}
