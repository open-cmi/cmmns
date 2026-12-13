package license

import (
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/auditlog"
	"github.com/open-cmi/cmmns/module/license"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/i18n"
	"github.com/open-cmi/gobase/essential/logger"
	"github.com/open-cmi/gobase/essential/webserver/router"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

func GetLicenseInfo(c *gin.Context) {

	licInfo := license.GetLicenseInfo()
	c.JSON(http.StatusOK, gin.H{
		"ret":  0,
		"msg":  "",
		"data": licInfo,
	})
}

func UploadLicenseFile(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)
	file, err := c.FormFile("file")
	if err != nil || file == nil {
		ah.InsertOperationLog(i18n.Sprintf("upload license file"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": "license file is required"})
		return
	}
	src, err := file.Open()
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload license file"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	defer src.Close()
	content, err := io.ReadAll(src)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload license file"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	err = license.VerifyLicenseContent(string(content))
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload license file"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	dst := license.GetLicensePath()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0600)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload license file"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}
	defer out.Close()

	_, err = out.Write(content)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("upload license file"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("upload license file"), true)

	go license.CheckLicenseValid()
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func SetProductSerial(c *gin.Context) {
	ah := auditlog.NewAuditHandler(c)

	var req struct {
		Serial  string `json:"serial"`
		Product string `json:"product"`
	}

	if err := ginparam.BindJSON(c, &req); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		ah.InsertOperationLog(i18n.Sprintf("set product serial"), false)
		return
	}
	if req.Product == "" {
		req.Product = "swapi"
	}
	logger.Debugf("set product serial: %s, %s", req.Serial, req.Product)
	err := license.SetProductSerial(req.Serial, req.Product)
	if err != nil {
		ah.InsertOperationLog(i18n.Sprintf("set product serial"), false)
		c.JSON(http.StatusOK, gin.H{"ret": -1, "msg": err.Error()})
		return
	}

	ah.InsertOperationLog(i18n.Sprintf("set product serial"), true)
	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
	})
}

func CheckLicense(c *gin.Context) {
	err := license.LicenseCheckError()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"ret": -1,
			"msg": err.Error(),
			"data": gin.H{
				"is_valid": false,
				"error":    err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ret": 0,
		"msg": "",
		"data": gin.H{
			"is_valid": true,
		},
	})
}

func init() {
	g := router.Group("/api/system/v1")
	g.OptionAuthAPI("GET", "/license/", GetLicenseInfo, role.PermCode("cmmns:license", role.PermView))
	g.OptionAuthAPI("GET", "/license/check/", CheckLicense)
	g.OptionAuthAPI("POST", "/license/upload/", UploadLicenseFile,
		role.PermCode("cmmns:license", role.PermImport),
	)
	g.OptionAuthAPI("POST", "/license/product-serial/", SetProductSerial, role.PermCode("cmmns:license", role.PermWrite))
}
