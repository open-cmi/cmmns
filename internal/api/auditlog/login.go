package auditlog

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/loginevent"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/webserver/router"
)

func ListLogin(c *gin.Context) {
	loginType := c.DefaultQuery("login_type", "all")
	status := c.DefaultQuery("status", "all")
	keyword := strings.TrimSpace(c.Query("keyword"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	count, results, err := loginevent.QueryLoginEvents(loginType, status, keyword, pageSize, offset)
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

func init() {
	g := router.Group("/api/auditlog/v1")
	g.MustAuthAPI("GET", "/login/", ListLogin,
		role.PermCode("cmmns:auditlog", role.PermView),
	)
}
