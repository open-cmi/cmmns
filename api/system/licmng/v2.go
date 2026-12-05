package licmng

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/licmng"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

func sanitizeLicenseFilename(m *licmng.LicenseModel) string {
	base := m.MCode
	if base == "" {
		base = m.ID
	}
	replacer := strings.NewReplacer("/", "_", "\\", "_", "\r", "", "\n", "", "\"", "")
	base = replacer.Replace(base)
	if base == "" {
		base = "license"
	}
	return fmt.Sprintf("%s-v2.lic", base)
}

func DownloadLicenseV2(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil {
		c.JSON(http.StatusForbidden, "")
		return
	}

	id := c.Query("id")
	m := licmng.Get(id)
	if m == nil {
		ah.InsertOperationLog(i18n.Sprintf("download v2 license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "license not found"})
		return
	}
	if userinfo.Role != "admin" && m.Username != userinfo.Username {
		ah.InsertOperationLog(i18n.Sprintf("download v2 license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "no permission"})
		return
	}

	content, err := licmng.CreateLicenseContentV2(m)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("download v2 license"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	fileName := sanitizeLicenseFilename(m)
	c.Writer.Header().Set("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	c.Writer.Header().Set("Content-Type", "application/octet-stream")
	if _, err = c.Writer.Write([]byte(content)); err != nil {
		ah.InsertOperationLog(i18n.Sprintf("download v2 license"), false)
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("download v2 license"), true)
}

func GetLicenseCodeV2(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	userinfo := ginparam.GetUserInfo(c)
	if userinfo == nil {
		c.JSON(http.StatusForbidden, "")
		return
	}

	id := c.Query("id")
	m := licmng.Get(id)
	if m == nil {
		ah.InsertOperationLog(i18n.Sprintf("get v2 license code"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "license not found"})
		return
	}
	if userinfo.Role != "admin" && m.Username != userinfo.Username {
		ah.InsertOperationLog(i18n.Sprintf("get v2 license code"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "no permission"})
		return
	}

	content, err := licmng.CreateLicenseContentV2(m)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("get v2 license code"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("get v2 license code"), true)
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": gin.H{
			"id":   m.ID,
			"code": content,
		},
	})
}

func init() {
	g := router.Group("/api/system/v1")
	g.MustAuthAPI("GET", "/licmng/v2/download/", DownloadLicenseV2, role.PermCode("licmng", role.PermExport))
	g.MustAuthAPI("GET", "/licmng/v2/code/", GetLicenseCodeV2, role.PermCode("licmng", role.PermExport))
}
