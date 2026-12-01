package licmng

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/licmng"
	"github.com/open-cmi/cmmns/module/rbac"
	"github.com/open-cmi/cmmns/module/user"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

// List list license
func QueryLicenseList(c *gin.Context) {

	query := ginparam.ParseListOption(c)

	userparam := ginparam.GetUser(c)
	username := userparam["username"].(string)
	role := userparam["role"].(string)

	var filter licmng.QueryFilter
	if role != "admin" {
		filter.User = username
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

	userparam := ginparam.GetUser(c)
	username := userparam["username"].(string)
	role := userparam["role"].(string)

	// 如果
	if req.Version == "enterprise" && role != "admin" {
		ah.InsertOperationLog(i18n.Sprintf("create enterprise license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "no permission"})
		return
	}

	_, err := licmng.CreateLicense(&req, username)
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
	userMap := ginparam.GetUser(c)
	if userMap == nil {
		c.JSON(http.StatusForbidden, "")
		return
	}

	userID, _ := userMap["id"].(string)
	usr := user.Get(userID)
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
	rbac.MustAuthAPI("system", "GET", "/licmng/", QueryLicenseList, rbac.PermCode("licmng", rbac.PermView), rbac.PermCode("licmng:dashboard", rbac.PermView))
	rbac.MustAuthAPI("system", "GET", "/licmng/statistics/", GetStatistics, rbac.PermCode("licmng:dashboard", rbac.PermView))
	rbac.MustAuthAPI("system", "GET", "/licmng/monthly-statistics/", GetMonthlyStatistics, rbac.PermCode("licmng:dashboard", rbac.PermView))
	rbac.MustAuthAPI("system", "POST", "/licmng/", CreateLicense, rbac.PermCode("licmng", rbac.PermWrite))
	rbac.MustAuthAPI("system", "GET", "/licmng/download/", DownloadLicense, rbac.PermCode("licmng", rbac.PermExport))
	rbac.MustAuthAPI("system", "DELETE", "/licmng/:id", DeleteLicense, rbac.PermCode("licmng", rbac.PermDelete))
}
