//go:build wireinject
// +build wireinject

package startup

import (
	"github.com/AlexLi-Dev/webook/config"
	"github.com/AlexLi-Dev/webook/internal/repository"
	"github.com/AlexLi-Dev/webook/internal/repository/cache"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
	"github.com/AlexLi-Dev/webook/internal/service"
	"github.com/AlexLi-Dev/webook/internal/service/sms"
	"github.com/AlexLi-Dev/webook/internal/service/sms/qq"
	"github.com/AlexLi-Dev/webook/internal/web"
	ijwt "github.com/AlexLi-Dev/webook/internal/web/jwt"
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
		// 1. 第三方服务
		InitEmailConfig,
		qq.NewEmailService,
		wire.Bind(new(sms.Servicev2), new(*qq.Service)),

		// 2. 基础组件
		InitDB,
		InitRedis,
		// ✅ 唯一的必须 Bind：*redis.Client 不是接口，但下游需要 Cmdable 接口
		wire.Bind(new(redis.Cmdable), new(*redis.Client)),

		// 3. 数据层 (以下构造函数都直接返回接口，不需要 Bind)
		dao.NewUserDAO,
		cache.NewUserCache,
		cache.NewCodeCache,
		repository.NewUserRepositoryv1,
		repository.NewCodeRepository,
		repository.NewArticleRepository,
		dao.NewGORMArticleDao,

		// 4. 业务层 (以下构造函数都直接返回接口，不需要 Bind)
		service.NewUserService,
		service.NewCodeService,
		service.NewArticleService,

		// 5. 接口层 (NewUserHandler 返回结构体，需要 Bind 成接口)
		web.NewUserHandler,
		web.NewArticleHandler,
		ijwt.NewRedisJWTHandler,

		InitHandlers,

		// 6. 中间件与最终组装
		InitMiddlewares,
		InitWebServer,
	)
	return nil, nil
}

//只要构造函数（NewXXX）的返回值写的是接口，wire.go 里就绝对不能写对应的 wire.Bind。
