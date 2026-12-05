package cmmns

import (
	"github.com/open-cmi/cmmns/module/auth/token"
	"github.com/open-cmi/cmmns/module/role"
	"github.com/open-cmi/gobase/essential/webserver/auth/session"
	webrouter "github.com/open-cmi/gobase/essential/webserver/router"
)

func init() {
	webrouter.UseAuthMiddleware(token.New(), session.New())
	webrouter.UsePermChecker(role.AllowUser)
}
