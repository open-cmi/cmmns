package setting

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/infra/time"
	"github.com/open-cmi/cmmns/module/rbac"
	"github.com/open-cmi/gobase/essential/i18n"
)

func GetNtpSetting(c *gin.Context) {
	m := time.GetTimeSetting()
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": *m})
}

func GetTimeZoneList(c *gin.Context) {
	arr, err := time.GetTimeZoneList()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": arr})
}

func SetTimeSetting(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var req time.SettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("set ntp setting"), false)
		return
	}
	err := time.SetTimeSetting(&req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("set ntp setting"), false)
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("set ntp setting"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func init() {
	rbac.OptionAuthAPI("system", "GET", "/time-setting/", GetNtpSetting, rbac.PermCode("cmmns:time_setting", rbac.PermView))
	rbac.OptionAuthAPI("system", "POST", "/time-setting/", SetTimeSetting, rbac.PermCode("cmmns:time_setting", rbac.PermWrite))
	rbac.OptionAuthAPI("system", "GET", "/time-setting/tz/", GetTimeZoneList, rbac.PermCode("cmmns:time_setting", rbac.PermView))
}
