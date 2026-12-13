package setting

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/infra/nginx"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

func GetServiceSetting(c *gin.Context) {
	m, err := nginx.GetServerSetting()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 1, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "data": *m})
}

func SetServiceSetting(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	var req nginx.ServerSetting

	if err := ginparam.BindJSON(c, &req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("set web service port"), false)
		return
	}
	err := nginx.ApplyServerSetting(&req)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("set web service port"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("set web service port"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func UploadWebSSL(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	certFile, err := c.FormFile("cert")
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload web ssl"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "missing cert file: " + err.Error()})
		return
	}
	keyFile, err := c.FormFile("key")
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload web ssl"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "missing key file: " + err.Error()})
		return
	}

	cf, err := certFile.Open()
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload web ssl"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	defer cf.Close()
	certData, err := io.ReadAll(cf)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload web ssl"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	kf, err := keyFile.Open()
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload web ssl"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	defer kf.Close()
	keyData, err := io.ReadAll(kf)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload web ssl"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	if err := nginx.ApplySSLCert(certData, keyData); err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload web ssl"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	ah.InsertOperationLog(i18n.Sprintf("upload web ssl"), true)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("POST", "/service/web-setting/", SetServiceSetting, role.PermCode("cmmns:service_setting", role.PermWrite))
	g.OptionAuthAPI("GET", "/service/web-setting/", GetServiceSetting, role.PermCode("cmmns:service_setting", role.PermView))
	g.OptionAuthAPI("POST", "/service/web-setting/ssl/", UploadWebSSL, role.PermCode("cmmns:service_setting", role.PermWrite))
}
