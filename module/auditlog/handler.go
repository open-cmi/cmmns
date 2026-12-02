package auditlog

import (
	"github.com/gin-gonic/gin"
	"github.com/open-cmi/gobase/pkg/ginparam"
)

type AuditLogHandler struct {
	Username string
	IP       string
}

func (h *AuditLogHandler) InsertLoginLog(username string, action string, success bool) error {
	return InsertLog(h.IP, username, LoginType, action, success)
}

func (h *AuditLogHandler) InsertOperationLog(action string, success bool) error {
	return InsertLog(h.IP, h.Username, OperationType, action, success)
}

func NewAuditHandler(c *gin.Context) *AuditLogHandler {
	ip := c.ClientIP()

	var username string
	userinfo := ginparam.GetUserInfo(c)
	if userinfo != nil {
		username = userinfo.Username
	}
	return &AuditLogHandler{
		IP:       ip,
		Username: username,
	}
}
