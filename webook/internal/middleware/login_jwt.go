// Author: Lutong.li
package middleware

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/AlexLi-Dev/webook/internal/web"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// jwt 登陆校验
type LoginJWTMiddlewareBuilder struct {
	whiteListUrlPath []string
}

func NewLoginJWTMiddlewareBuilder() *LoginJWTMiddlewareBuilder {
	return &LoginJWTMiddlewareBuilder{}
}

func (l *LoginJWTMiddlewareBuilder) Build() gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, urlpath := range l.whiteListUrlPath {
			if c.Request.RequestURI == urlpath {
				c.Next()
				return
			}
		}
		// 使用jwt校验
		tokenstr := c.GetHeader("Authorization")
		if tokenstr == "" {
			//c.AbortWithStatus(http.StatusUnauthorized)
			//return
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "未登陆",
			})
			return
		}
		segs := strings.SplitN(tokenstr, " ", 2)
		if len(segs) != 2 {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		tokenstr = segs[1]
		claims := &web.UserClaims{} //这里一定要传入，因为涉及解析要修改值，不让拿不到值（值拷贝的原因）
		token, err := jwt.ParseWithClaims(tokenstr, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte("OZxaVdAi3yP0sRLbtMoWOONXf43XddQp"), nil
		})
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		if token == nil || !token.Valid || claims.Uid == 0 {
			//c.AbortWithStatus(http.StatusUnauthorized)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "未登陆",
			})
			return
		}
		if claims.UserAgent != c.Request.UserAgent() {
			//c.AbortWithStatus(http.StatusUnauthorized)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "浏览器标识不一样",
			})
			return
		}

		//每10秒刷新一次
		now := time.Now()

		if claims.ExpiresAt != nil && claims.ExpiresAt.Sub(now) < time.Second*50 {
			claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Minute))
			tokenstr, err = token.SignedString([]byte("OZxaVdAi3yP0sRLbtMoWOONXf43XddQp"))
			if err != nil {
				//记录日志
				log.Println("jwt 续约失败", err)
			}
			c.Header("Authorization", "Bearer "+tokenstr)
		}

		c.Set("claims_userid", claims.Uid)
		c.Next()
	}
}

func (l *LoginJWTMiddlewareBuilder) WhiteListURLPATH(urlpath string) *LoginJWTMiddlewareBuilder {
	l.whiteListUrlPath = append(l.whiteListUrlPath, urlpath)
	return l
}
