package setting

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/infra/ssh"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

func GetSSHService(c *gin.Context) {
	m := ssh.GetSSHServiceSetting()
	if m == nil {
		c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": *m})
}

func SetSSHService(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	var req ssh.SetSSHServiceRequest

	if err := ginparam.BindJSON(c, &req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("set ssh service"), false)
		return
	}
	err := ssh.SetSSHServiceSetting(&req)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("set ssh service"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	ah.InsertOperationLog(i18n.Sprintf("set ssh service"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("POST", "/service/ssh-setting/", SetSSHService, role.PermCode("cmmns:service_setting", role.PermWrite))
	g.OptionAuthAPI("GET", "/service/ssh-setting/", GetSSHService, role.PermCode("cmmns:service_setting", role.PermView))
}
