package token

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	authtoken "github.com/open-cmi/cmmns/module/auth/token"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

func CreateAPIToken(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	var req authtoken.CreateRequest
	if err := ginparam.BindJSON(c, &req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("create api token"), false)
		return
	}

	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "user data is empty"})
		ah.InsertOperationLog(i18n.Sprintf("create api token"), false)
		return
	}

	res, err := authtoken.Create(req.Name, userinfo, req.ExpireDay)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("create api token"), false)
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("create api token"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": res})
}

func DeleteAPIToken(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	var req authtoken.DeleteRequest
	if err := ginparam.BindJSON(c, &req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("delete api token"), false)
		return
	}

	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "user data is empty"})
		ah.InsertOperationLog(i18n.Sprintf("delete api token"), false)
		return
	}

	if err := authtoken.Delete(req.ID, userinfo.UserID, userinfo.Role == "admin"); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("delete api token"), false)
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("delete api token"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func QueryAPITokenList(c *gin.Context) {
	query := ginparam.ParseListOption(c)
	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "user data is empty"})
		return
	}

	filterUserID := userinfo.UserID
	if userinfo.Role == "admin" {
		filterUserID = ""
	}

	count, tokens, err := authtoken.QueryList(&query, filterUserID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": 1,
			"msg": i18n.Sprintf("list api tokens failed"),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": map[string]interface{}{
			"count":   count,
			"results": tokens,
		},
	})
}

func init() {
	g := router.Group("/api/token/v1")
	g.MustAuthAPI("POST", "/api/", CreateAPIToken, role.PermCode("cmmns:token", role.PermWrite))
	g.MustAuthAPI("POST", "/api/delete/", DeleteAPIToken, role.PermCode("cmmns:token", role.PermDelete))
	g.MustAuthAPI("GET", "/api/", QueryAPITokenList, role.PermCode("cmmns:token", role.PermView))
}
