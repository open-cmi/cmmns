package sysinfo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/cmmns/module/system"
	"github.com/open-cmi/gobase/essential/webserver/router"
)

func GetSystemStatusInfo(c *gin.Context) {
	sysinfo, err := system.GetSystemStatusInfo()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": sysinfo})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("GET", "/system-status/", GetSystemStatusInfo,
		role.PermCode("cmmns:sysinfo", role.PermView),
		role.PermCode("cmmns:status", role.PermView),
	)
}
