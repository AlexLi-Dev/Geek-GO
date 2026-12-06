// Author: Lutong.li
package middleware

import (
	"net/http"

	ijwt "github.com/AlexLi-Dev/webook/internal/web/jwt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

// jwt 登陆校验
type LoginJWTMiddlewareBuilder struct {
	whiteListUrlPath []string
	cmd              redis.Cmdable
	ijwt.Handler
}

func NewLoginJWTMiddlewareBuilder(hdl ijwt.Handler) *LoginJWTMiddlewareBuilder {
	return &LoginJWTMiddlewareBuilder{
		Handler: hdl,
	}
}

func (l *LoginJWTMiddlewareBuilder) Build() gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, urlpath := range l.whiteListUrlPath {
			if c.Request.URL.Path == urlpath {
				c.Next()
				return
			}
		}
		// 使用jwt校验
		//tokenstr := c.GetHeader("Authorization")
		//if tokenstr == "" {
		//	//c.AbortWithStatus(http.StatusUnauthorized)
		//	//return
		//	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		//		"code":    http.StatusUnauthorized,
		//		"message": "未登陆",
		//	})
		//	return
		//}
		//segs := strings.SplitN(tokenstr, " ", 2)
		//if len(segs) != 2 {
		//	c.AbortWithStatus(http.StatusUnauthorized)
		//	return
		//}
		//tokenstr = segs[1]
		tokenStr := l.ExtractToken(c)
		var uc ijwt.UserClaims
		token, err := jwt.ParseWithClaims(tokenStr, &uc, func(token *jwt.Token) (interface{}, error) {
			return ijwt.JWTKey, nil
		})
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		if token == nil || !token.Valid || uc.Uid == 0 {
			//c.AbortWithStatus(http.StatusUnauthorized)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "未登陆",
			})
			return
		}
		if uc.UserAgent != c.Request.UserAgent() {
			//c.AbortWithStatus(http.StatusUnauthorized)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "浏览器标识不一样",
			})
			return
		}

		err = l.CheckSession(c, uc.Ssid)
		if err != nil {
			// token 无效或者 redis 有问题
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		//每10秒刷新一次
		//now := time.Now()
		//
		//if claims.ExpiresAt != nil && claims.ExpiresAt.Sub(now) < time.Second*50 {
		//	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Minute))
		//	tokenstr, err = token.SignedString([]byte("OZxaVdAi3yP0sRLbtMoWOONXf43XddQp"))
		//	if err != nil {
		//		//记录日志
		//		log.Println("jwt 续约失败", err)
		//	}
		//	c.Header("Authorization", "Bearer "+tokenstr)
		//}

		c.Set("claims", uc)
		c.Next()
	}
}

func (l *LoginJWTMiddlewareBuilder) WhiteListURLPATH(urlpath string) *LoginJWTMiddlewareBuilder {
	l.whiteListUrlPath = append(l.whiteListUrlPath, urlpath)
	return l
}
