package license

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/license"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
)

func ActivateV2License(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var req struct {
		License string `json:"license" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		ah.InsertOperationLog(i18n.Sprintf("activate v2 license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	if err := license.ActivateV2License(req.License); err != nil {
		ah.InsertOperationLog(i18n.Sprintf("activate v2 license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("activate v2 license"), true)
	go license.CheckLicenseValid()
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("POST", "/license/v2/activate/", ActivateV2License, role.PermCode("cmmns:license", role.PermWrite))
}
