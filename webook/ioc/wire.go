//go:build wireinject
// +build wireinject

package ioc

import (
	"github.com/AlexLi-Dev/webook/config"
	"github.com/AlexLi-Dev/webook/internal/repository"
	"github.com/AlexLi-Dev/webook/internal/repository/cache"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
	"github.com/AlexLi-Dev/webook/internal/service"
	"github.com/AlexLi-Dev/webook/internal/service/sms/qq"
	"github.com/AlexLi-Dev/webook/internal/web"
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

func InitEmailConfig() qq.Config {
	return qq.Config{
		FromEmail: config.Config.SMSConfig.FromEmail,
		AuthCode:  config.Config.SMSConfig.AuthCode,
	}
}

func InitApp() (*gin.Engine, error) {
	wire.Build(
		// 第三方服务配置
		InitEmailConfig,
		qq.NewEmailService,

		// 基础组件
		InitDB,
		InitRedis,

		// 接口绑定
		wire.Bind(new(redis.Cmdable), new(*redis.Client)),
		wire.Bind(new(web.Handler), new(*web.UserHandler)),

		// 数据层
		dao.NewUserDAO,
		cache.NewUserCache,
		cache.NewCodeCache,
		repository.NewUserRepository,
		repository.NewCodeRepository,

		// 业务层
		service.NewUserService,
		service.NewCodeService,

		// 接口层
		web.NewUserHandler,

		// 中间件层
		InitMiddlewares,

		// ✅ 最终组装：它是唯一返回 *gin.Engine 的 Provider
		InitWebServer,
	)
	return nil, nil
}
