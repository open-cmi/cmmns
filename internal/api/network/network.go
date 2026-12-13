package network

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/network"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

func SetNetwork(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var conf network.ConfigRequest

	if err := ginparam.BindJSON(c, &conf); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("set network"), false)
		return
	}

	err := network.Set(&conf)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("set network"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("set network"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func GetNetwork(c *gin.Context) {

	conf := network.Get()

	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": map[string]interface{}{
		"setting": conf,
	}})
}

func GetNetworkStatus(c *gin.Context) {
	count, status, err := network.GetStatus()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": map[string]interface{}{
			"count":   count,
			"results": status,
		}})
}

func BlinkingNetworkInterface(c *gin.Context) {
	var req network.BlinkingRequest

	if err := ginparam.BindJSON(c, &req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	err := network.BlinkingInterface(&req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func SetManagementInterface(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var req network.SetManagementInterfaceRequest

	if err := ginparam.BindJSON(c, &req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("set management interface"), false)
		return
	}

	err := network.SetManagementInterface(&req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("set management interface"), false)

		return
	}
	ah.InsertOperationLog(i18n.Sprintf("set management interface"), true)

	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func GetAvailableManagementInterface(c *gin.Context) {
	devices, err := network.GetAvailableManagementInterface()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ret":  0,
		"msg":  "",
		"data": devices,
	})
}

func init() {
	g := router.Group("/api/network/v1/")
	g.MustAuthAPI("GET", "/", GetNetwork, role.PermCode("cmmns:network", role.PermView))
	g.MustAuthAPI("POST", "/", SetNetwork, role.PermCode("cmmns:network", role.PermWrite))
	g.MustAuthAPI("GET", "/status/", GetNetworkStatus, role.PermCode("cmmns:network", role.PermView))
	g.MustAuthAPI("POST", "/blinking/", BlinkingNetworkInterface, role.PermCode("cmmns:network", role.PermWrite))
	g.MustAuthAPI("POST", "/management-interface/", SetManagementInterface, role.PermCode("cmmns:network", role.PermWrite))
	g.MustAuthAPI("GET", "/available-management-interface/", GetAvailableManagementInterface, role.PermCode("cmmns:network", role.PermView))
}
