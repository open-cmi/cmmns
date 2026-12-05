package sysinfo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/cmmns/module/system"
	"github.com/open-cmi/gobase/essential/webserver/router"
)

func GetBasicHostInfo(c *gin.Context) {
	sysinfo, err := system.GetBasicHostInfo()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": sysinfo})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("GET", "/basic-info/", GetBasicHostInfo, role.PermCode("cmmns:sysinfo", role.PermView))
}
