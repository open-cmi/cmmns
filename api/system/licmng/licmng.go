package licmng

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/licmng"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/cmmns/module/user"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

// List list license
func QueryLicenseList(c *gin.Context) {

	query := ginparam.ParseListOption(c)

	userinfo := ginparam.GetUserInfo(c)

	var filter licmng.QueryFilter
	if userinfo != nil && userinfo.Role != "admin" {
		filter.User = userinfo.Username
	}

	customer := c.Query("customer")
	if customer != "" {
		filter.Customer = customer
	}

	prod := c.Query("prod")
	if prod != "" {
		filter.Prod = prod
	}

	version := c.Query("version")
	if version != "" {
		filter.Version = version
	}

	model := c.Query("model")
	if model != "" {
		filter.Model = model
	}

	mcode := c.Query("mcode")
	if mcode != "" {
		filter.MCode = mcode
	}

	count, lics, err := licmng.QueryLicenseList(&query, &filter)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf("query license list failed"),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": map[string]interface{}{
			"count":   count,
			"results": lics,
		},
	})
}

func CreateLicense(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	var req licmng.CreateLicenseRequest

	if !licmng.IsEnable() {
		c.String(http.StatusNotFound, "404 Not Found")
		ah.InsertOperationLog(i18n.Sprintf("create license"), false)
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("create license"), false)
		return
	}

	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil {
		c.JSON(http.StatusForbidden, "")
		return
	}

	// 如果
	if req.Version == "enterprise" && userinfo.Role != "admin" {
		ah.InsertOperationLog(i18n.Sprintf("create enterprise license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "no permission"})
		return
	}

	_, err := licmng.CreateLicense(&req, userinfo.Username)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("create license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("create license"), true)
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func DeleteLicense(c *gin.Context) {
	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil {
		c.JSON(http.StatusForbidden, "")
		return
	}

	usr := user.Get(userinfo.UserID)
	if usr == nil {
		c.JSON(http.StatusForbidden, "")
		return
	}

	ah := auditlog.NewAuditHandler(c)
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "license should not be empty"})
		ah.InsertOperationLog(i18n.Sprintf("delete license"), false)
		return
	}

	err := licmng.DeleteLicense(id)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("delete license"), false)

		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	ah.InsertOperationLog(i18n.Sprintf("delete license"), true)

	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func DownloadLicense(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	id := c.Query("id")
	m := licmng.Get(id)
	if m == nil {
		ah.InsertOperationLog(i18n.Sprintf("download license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "license not found"})
		return
	}

	content, err := licmng.CreateLicenseContent(m)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("download license"), false)

		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	fileName := fmt.Sprintf("%s.lic", m.MCode)

	c.Writer.Header().Add("Content-Disposition", "attachment; filename="+fileName)
	c.Writer.Header().Add("Content-Type", "application/octet-stream")

	_, err = c.Writer.Write([]byte(content))
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("download license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -2, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("download license"), true)
}

func GetStatistics(c *gin.Context) {

	yearStr := c.Query("year")
	product := c.Query("product")

	year, _ := strconv.Atoi(yearStr)

	var filter licmng.StatFilter
	filter.Product = product
	filter.Year = year

	userinfo := ginparam.GetUserInfo(c)
	if userinfo != nil && userinfo.Role != "admin" {
		filter.Username = userinfo.Username
	}

	stats, err := licmng.GetStatistics(&filter)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret":  0,
		"msg":  "",
		"data": stats,
	})
}

func GetMonthlyStatistics(c *gin.Context) {
	monthsStr := c.DefaultQuery("months", "12")
	months, _ := strconv.Atoi(monthsStr)
	if months <= 0 {
		months = 12
	}

	stats, err := licmng.GetMonthlyStatistics(months)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret":  0,
		"msg":  "",
		"data": stats,
	})
}

func init() {
	g := router.Group("/api/system/v1")
	g.MustAuthAPI("GET", "/licmng/", QueryLicenseList, role.PermCode("licmng", role.PermView), role.PermCode("licmng:dashboard", role.PermView))
	g.MustAuthAPI("GET", "/licmng/statistics/", GetStatistics, role.PermCode("licmng:dashboard", role.PermView))
	g.MustAuthAPI("GET", "/licmng/monthly-statistics/", GetMonthlyStatistics, role.PermCode("licmng:dashboard", role.PermView))
	g.MustAuthAPI("POST", "/licmng/", CreateLicense, role.PermCode("licmng", role.PermWrite))
	g.MustAuthAPI("GET", "/licmng/download/", DownloadLicense, role.PermCode("licmng", role.PermExport))
	g.MustAuthAPI("DELETE", "/licmng/:id", DeleteLicense, role.PermCode("licmng", role.PermDelete))
}
