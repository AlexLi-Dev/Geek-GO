package startup

import (
	"time"

	"github.com/AlexLi-Dev/webook/config"
	"github.com/AlexLi-Dev/webook/internal/middleware"
	ijwt "github.com/AlexLi-Dev/webook/internal/web/jwt"
	"github.com/AlexLi-Dev/webook/pkg/ginx/middlewares/sliding_window"
	"github.com/gin-gonic/gin"
)

func InitMiddlewares(hdl ijwt.Handler) []gin.HandlerFunc {
	mdcors := middleware.NewMiddlewareCors()
	cors := mdcors.Build()

	jwt := middleware.NewLoginJWTMiddlewareBuilder(hdl).
		WhiteListURLPATH("/users/login").
		WhiteListURLPATH("/users/signup").
		WhiteListURLPATH("/users/login_sms/code/send").
		WhiteListURLPATH("/users/login_sms").
		WhiteListURLPATH("/users/refresh_token").
		Build()

	limiter := sliding_window.NewRedisSlidingWindow(config.Config.Rsc.Addr)
	rateLimit := limiter.SlidingWindowLimit(20*time.Second, 10)

	return []gin.HandlerFunc{cors, jwt, rateLimit}
}
