package upgrademng

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/eyas"
)

func GetCurrentVersion(c *gin.Context) {
	v, err := eyas.CurrentVersion()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ret":  0,
		"msg":  "",
		"data": v,
	})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("GET", "/upgrade-mng/current-version/", GetCurrentVersion,
		role.PermCode("cmmns:upgrade", role.PermView),
	)
}
