package role

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

func GetAllRoleNames(c *gin.Context) {
	names, err := role.GetAllRoleNames()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ret":  0,
		"msg":  "",
		"data": names,
	})
}

func RoleList(c *gin.Context) {
	param := ginparam.ParseListOption(c)

	count, results, err := role.RoleList(&param)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": map[string]interface{}{
			"count":   count,
			"results": results,
		},
	})
}

func DeleteRole(c *gin.Context) {
	var apimsg role.RoleDeleteRequest
	if err := ginparam.BindJSON(c, &apimsg); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	userinfo := ginparam.GetUserInfo(c)
	var curRole string
	if userinfo != nil {
		curRole = userinfo.Role
	}
	if curRole == apimsg.ID {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": i18n.Sprintf("no permission")})
		return
	}

	role := role.GetByID(apimsg.ID)
	if role == nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": i18n.Sprintf("role is not exist")})
		return
	}

	if role.Name == curRole {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": i18n.Sprintf("the role can not be deleted")})
		return
	}

	if role.Preset {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": i18n.Sprintf("preset role can not be deleted")})
		return
	}

	err := role.Remove()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func CreateRole(c *gin.Context) {
	var apimsg struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	}
	if err := ginparam.BindJSON(c, &apimsg); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil || userinfo.Role != "admin" {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": i18n.Sprintf("no permission")})
		return
	}

	err := role.CreateRole(apimsg.Name, apimsg.Description, apimsg.Permissions)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func EditRole(c *gin.Context) {
	var apimsg struct {
		ID          string   `json:"id"`
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	}
	if err := ginparam.BindJSON(c, &apimsg); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil || userinfo.Role != "admin" {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": i18n.Sprintf("no permission")})
		return
	}

	err := role.EditRole(apimsg.ID, apimsg.Name, apimsg.Description, apimsg.Permissions)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func GetRolePerms(c *gin.Context) {
	id := c.Param("id")
	perms, err := role.GetRolePermsByID(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": gin.H{
			"permissions": perms,
		},
	})
}

func init() {
	g := router.Group("/api/role/v1")
	g.MustAuthAPI("GET", "/", RoleList,
		role.PermCode("cmmns:rbac", role.PermView),
		role.PermCode("cmmns:user", role.PermView),
	)
	g.MustAuthAPI("POST", "/", CreateRole, role.PermCode("cmmns:rbac", role.PermWrite))
	g.MustAuthAPI("POST", "/create/", CreateRole, role.PermCode("cmmns:rbac", role.PermWrite))
	g.MustAuthAPI("POST", "/edit/", EditRole, role.PermCode("cmmns:rbac", role.PermWrite))
	g.MustAuthAPI("PUT", "/", EditRole, role.PermCode("cmmns:rbac", role.PermWrite))
	g.MustAuthAPI("POST", "/delete/", DeleteRole, role.PermCode("cmmns:rbac", role.PermDelete))
	g.MustAuthAPI("GET", "/perms/:id", GetRolePerms, role.PermCode("cmmns:rbac", role.PermView))
	// GetAllRoleNames 属于纯只读元数据（供下拉框/筛选框使用），只要登录认证成功即可获取
	g.MustAuthAPI("GET", "/name-list/", GetAllRoleNames)
}
