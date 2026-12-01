package router

import (
	"github.com/gin-gonic/gin"
	"github.com/open-cmi/cmmns/module/rbac"
	"github.com/open-cmi/cmmns/router/middleware"
	"github.com/open-cmi/gobase/essential/webserver"
)

func initRouter(e *gin.Engine) {
	// init webserver
	middleware.DefaultMiddleware(e)

	middleware.SessionMiddleware(e)
	middleware.JWTMiddleware(e)
	rbac.UnauthInit(e)
	if gRouterConf.Auth {
		rbac.OptionAuthInit(e, middleware.AuthMiddleware())
	} else {
		rbac.OptionAuthInit(e)
	}
	rbac.MustAuthInit(e)
}

func init() {
	webserver.RegisterRouter(initRouter)
}
