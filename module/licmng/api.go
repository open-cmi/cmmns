package licmng

import (
	"crypto/md5"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/sqldb"
	"github.com/open-cmi/gobase/pkg/ginparam"
	"github.com/open-cmi/gobase/pkg/sqlhelper"
)

type QueryFilter struct {
	// 权限/常驻筛选
	User string `form:"-"`
	Prod string `form:"prod"`

	// 简略搜索（与下方详细字段二选一）
	Keyword string `form:"keyword"`

	// 详细搜索
	Customer string `form:"customer"`
	Version  string `form:"version"`
	Model    string `form:"model"`
	MCode    string `form:"mcode"`
}

func QueryLicenseList(query *ginparam.ListOption, filter *QueryFilter) (int, []LicenseModel, error) {
	db := sqldb.GetDB()

	var lics []LicenseModel = []LicenseModel{}

	var conds []string
	var args []interface{}

	if filter != nil {
		// 1. 权限/常驻筛选
		if filter.User != "" {
			conds = append(conds, "username=?")
			args = append(args, filter.User)
		}

		if filter.Prod != "" {
			conds = append(conds, sqlhelper.LikeExpr("prod"))
			args = append(args, sqlhelper.LikeContains(filter.Prod))
		}

		// 2. 简略搜索与详细搜索二选一
		if filter.Keyword != "" {
			conds = append(conds, "("+sqlhelper.LikeExpr("customer")+" or "+sqlhelper.LikeExpr("mcode")+")")
			kw := sqlhelper.LikeContains(filter.Keyword)
			args = append(args, kw, kw)
		} else {
			if filter.Customer != "" {
				conds = append(conds, sqlhelper.LikeExpr("customer"))
				args = append(args, sqlhelper.LikeContains(filter.Customer))
			}

			if filter.Version != "" {
				conds = append(conds, "version=?")
				args = append(args, filter.Version)
			}

			if filter.Model != "" {
				conds = append(conds, "model=?")
				args = append(args, filter.Model)
			}

			if filter.MCode != "" {
				conds = append(conds, sqlhelper.LikeExpr("mcode"))
				args = append(args, sqlhelper.LikeContains(filter.MCode))
			}
		}
	}

	var whereClause string
	if len(conds) > 0 {
		whereClause = " where " + strings.Join(conds, " and ")
	}
	countClause := "select count(*) from license"

	countClause += whereClause
	row := db.QueryRow(db.Rebind(countClause), args...)

	var count int
	err := row.Scan(&count)
	if err != nil {
		logger.Errorf("license list count failed, %s\n", err.Error())
		return 0, lics, errors.New("list count failed")
	}

	queryClause := `select * from license`
	finalClause := sqlhelper.BuildFinalClause(query, []string{"created_time", "expire_time"})
	queryClause += (whereClause + finalClause)
	rows, err := db.Queryx(db.Rebind(queryClause), args...)
	if err != nil {
		// 没有的话，也不需要报错
		return count, lics, nil
	}
	defer rows.Close()
	for rows.Next() {
		var item LicenseModel
		err := rows.StructScan(&item)
		if err != nil {
			logger.Errorf("license struct scan failed %s\n", err.Error())
			break
		}
		item.Serial = GenerateSerial(item.Version, item.Model, item.MCode, item.ExpireTime)

		lics = append(lics, item)
	}
	return count, lics, err
}

func CreateLicense(req *CreateLicenseRequest, username string) (*LicenseModel, error) {
	if req.Version != "trial" && req.Version != "pro" && req.Version != "enterprise" {
		return nil, fmt.Errorf("not supported version")
	}

	if req.Version == "pro" && req.MCode == "" {
		return nil, fmt.Errorf("machine code should not be empty")
	}

	if req.Version == "trial" && (req.ValidPeriod < 1 || req.ValidPeriod > 6) {
		return nil, fmt.Errorf("invalid period")
	}

	if req.Model != "standard" && req.Model != "mini" {
		return nil, fmt.Errorf("invalid model")
	}

	p := time.Now()
	if req.Version == "trial" {
		p = p.AddDate(0, req.ValidPeriod, 0)
	} else {
		p = p.AddDate(0, 999*12, 0)
	}

	m := New()
	m.Customer = req.Customer
	m.Prod = req.Prod
	m.Version = req.Version
	m.Modules = req.Modules
	m.ExpireTime = p.Unix()
	m.MCode = req.MCode
	m.Model = req.Model
	m.Username = username
	err := m.Save()
	return m, err
}

func DeleteLicense(id string) error {
	m := Get(id)
	if m == nil {
		return errors.New("license is not existing")
	}
	return m.Remove()
}

func GenerateGeneralSerial(mcode string) string {
	str := fmt.Sprintf("swapi-%s-mcode", mcode)
	bs64 := base64.StdEncoding.EncodeToString([]byte(str))

	result := md5.Sum([]byte(bs64))

	serial := fmt.Sprintf("0000%02x-%02x%02x%02x%02x%02x-%02x%02x%02x%02x%02x-%02x%02x%02x%02x%02x", result[0], result[1], result[2], result[3], result[4],
		result[5], result[6], result[7], result[8], result[9], result[10], result[11], result[12], result[13], result[14], result[15])
	return serial
}

func GenerateSerial(version string, model string, mcode string, expire int64) string {
	if version == "enterprise" {
		mcode = ""
	}
	str := fmt.Sprintf("%s-%s-%s", version, model, mcode)
	bs64 := base64.StdEncoding.EncodeToString([]byte(str))

	result := md5.Sum([]byte(bs64))

	serial := fmt.Sprintf("000%02x-%02x%02x%02x%02x%02x-%02x%02x%02x%02x%02x-%02x%02x%02x%02x%02x-%x", result[0], result[1], result[2], result[3], result[4],
		result[5], result[6], result[7], result[8], result[9], result[10], result[11], result[12], result[13], result[14], result[15], expire)
	return serial
}

func IsEnable() bool {
	return gConf.Enable
}
