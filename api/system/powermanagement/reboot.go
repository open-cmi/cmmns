package powermanagement

import (
	"net/http"
	"os/exec"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

func Reboot(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil || userinfo.Role != "admin" {
		ah.InsertOperationLog(i18n.Sprintf("reboot system"), false)
		c.JSON(http.StatusForbidden, "")
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("reboot system"), true)
	exec.Command("/bin/sh", "-c", "reboot -f").Output()
	c.JSON(200, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func ShutDown(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil || userinfo.Role != "admin" {
		ah.InsertOperationLog(i18n.Sprintf("shutdown system"), false)
		c.JSON(http.StatusForbidden, "")
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("shutdown system"), true)
	exec.Command("/bin/sh", "-c", "shutdown -h now").Output()
	c.JSON(200, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("POST", "/power-management/reboot/", Reboot, role.PermCode("cmmns:power_management", role.PermWrite))
	g.OptionAuthAPI("POST", "/power-management/shutdown/", ShutDown, role.PermCode("cmmns:power_management", role.PermWrite))
}
