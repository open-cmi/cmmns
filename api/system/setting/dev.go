package setting

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/dev"
)

func GetDevID(c *gin.Context) {

	deviceID := dev.GetDeviceID()

	// 返回LAN参数
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": map[string]interface{}{
			"id": deviceID,
		},
	})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("GET", "/device/", GetDevID, role.PermCode("cmmns:license", role.PermView))
}
