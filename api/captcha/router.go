package captcha

import (
	"github.com/open-cmi/gobase/essential/webserver/router"
)

func init() {
	g := router.Group("/api/captcha/v1")
	g.UnauthAPI("GET", "/", GetID)
	g.UnauthAPI("GET", "/:id", GetPic)
}
