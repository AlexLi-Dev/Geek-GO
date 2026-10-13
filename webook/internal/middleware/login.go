// Author: Lutong.li
package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type LoginMiddlewareBuilder struct {
	whiteListUrlPath []string
}

func NewLoginMiddlewareBuilder() *LoginMiddlewareBuilder {
	return &LoginMiddlewareBuilder{}
}

func (l *LoginMiddlewareBuilder) Build() gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, urlpath := range l.whiteListUrlPath {
			if c.Request.RequestURI == urlpath {
				return
			}
		}
		sess := sessions.Default(c)
		id := sess.Get("userid")
		if id == nil {
			//没有登陆
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

	}
}

func (l *LoginMiddlewareBuilder) WhiteListURLPATH(urlpath string) *LoginMiddlewareBuilder {
	l.whiteListUrlPath = append(l.whiteListUrlPath, urlpath)
	return l
}
