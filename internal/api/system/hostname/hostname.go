package sysinfo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/cmmns/module/system/hostname"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

func SetHostname(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var req hostname.SetRequest

	if err := ginparam.BindJSON(c, &req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("set host name"), false)
		return
	}
	err := hostname.Set(&req)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("set host name"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("set host name"), true)
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("POST", "/hostname/", SetHostname, role.PermCode("cmmns:sysinfo", role.PermWrite))
}
