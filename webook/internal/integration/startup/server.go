package startup

import (
	"github.com/AlexLi-Dev/webook/internal/web"
	"github.com/gin-gonic/gin"
)

// // InitWebServer 负责创建引擎、挂载中间件、注册路由，并最终返回引擎
// func InitWebServer(
//
//	mdls []gin.HandlerFunc,
//	userHandler web.Handler,
//
//	) *gin.Engine {
//		server := gin.Default()
//		server.Use(mdls...)
//		userHandler.RegisterRoutes(server)
//		return server
//	}
func InitWebServer(
	mdls []gin.HandlerFunc,
	handlers []web.Handler, // ✅ 接收切片
) *gin.Engine {
	server := gin.Default()
	server.Use(mdls...)

	for _, h := range handlers {
		h.RegisterRoutes(server)
	}

	return server
}
