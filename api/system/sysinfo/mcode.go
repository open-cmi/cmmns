package sysinfo

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/dev"
)

func GetDeviceInfo(c *gin.Context) {
	mcode := dev.GetDeviceID()
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": mcode})
}

func init() {
	g := router.Group("/api/system/v1")
	g.UnauthAPI("GET", "/mcode/", GetDeviceInfo)
}
