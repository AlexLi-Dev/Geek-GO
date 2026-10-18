// Author: Lutong.li
package main

import (
	"time"

	"github.com/AlexLi-Dev/webook/config"
	"github.com/AlexLi-Dev/webook/internal/middleware"
	"github.com/AlexLi-Dev/webook/internal/repository"
	"github.com/AlexLi-Dev/webook/internal/repository/cache"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
	"github.com/AlexLi-Dev/webook/internal/service"
	"github.com/AlexLi-Dev/webook/internal/service/sms/qq"
	"github.com/AlexLi-Dev/webook/internal/web"
	"github.com/AlexLi-Dev/webook/pkg/ginx/middlewares/sliding_window"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	db := initDB()
	server := initWeb()
	initUser(server, db)
	if err := server.Run(":8080"); err != nil {
		panic(err)
	}
}

func initUser(server *gin.Engine, db *gorm.DB) {
	userdao := dao.NewUserDAO(db)

	redisclient := redis.NewClient(&redis.Options{
		Addr: config.Config.Rsc.Addr,
	})

	usercache := cache.NewUserCache(redisclient)
	repo := repository.NewUserRepository(userdao, usercache)
	svc := service.NewUserService(repo)
	codecache := cache.NewCodeCache(redisclient)
	coderepo := repository.NewCodeRepository(codecache)
	/*
		fromEmail :"2119084416@qq.com",
		authCode : "wfegtvaccjykciig",
	*/
	emailnotify := qq.NewEmailService("2119084416@qq.com", "wfegtvaccjykciig")
	smssvc := service.NewCodeService(coderepo, emailnotify)

	us := web.NewUserHandler(svc, smssvc)

	us.RegisterRoutes(server)
}

func initWeb() *gin.Engine {
	server := gin.Default()
	////cors
	mdcors := middleware.NewMiddlewareCors()
	server.Use(mdcors.Build())

	// 测试使用的
	//store := cookie.NewStore([]byte("PdfmDdY3oI6CrXno8AcpEvoE3Lej0edDlqEh2GSc6QwKhxZqWdM9CsnvSS6qmrme"),
	//	[]byte("cHsREqGDJy9Vs4DOb4QvQv1UhTSe1GblDvpqNoHKx5pA3rcjI0YDWZfWnbNoA4eS")) // 找个生成64位的网站，直接生成

	//使用redis做session
	//store, err := redis.NewStore(16, "tcp", "127.0.0.1:16379", "", "",
	//	[]byte("OZxaVdAi3yP0sRLbtMoWOONXf43XddQp"),
	//	[]byte("7KuIxLnw61StS69YbJ1qtVuXcfwOXCVl"))
	//
	//if err != nil {
	//	panic(err)
	//}

	//server.Use(sessions.Sessions("mysession", store))
	//mddlesession := middleware.NewLoginMiddlewareBuilder().
	//	WhiteListURLPATH("/users/login").
	//	WhiteListURLPATH("/users/signup").
	//	Build()
	//server.Use(mddlesession)

	// jwt的验证
	mddlejwtlogin := middleware.NewLoginJWTMiddlewareBuilder().
		WhiteListURLPATH("/users/login").
		WhiteListURLPATH("/users/signup").
		WhiteListURLPATH("/users/login_sms/code/send").
		WhiteListURLPATH("/users/login_sms").
		Build()
	server.Use(mddlejwtlogin)

	// gin增强redis分布式滑动窗口限流器
	limiter := sliding_window.NewRedisSlidingWindow(config.Config.Rsc.Addr)
	server.Use(limiter.SlidingWindowLimit(20*time.Second, 10))

	return server
}

func initDB() *gorm.DB {
	dsn := config.Config.DB.DSN
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		//DryRun: true,
	})
	//数据库是否连接成功
	if err != nil {
		panic(err)
	}
	//创建表是否成功
	if dao.InitTable(db); err != nil {
		panic(err)
	}
	return db
}
