// Author: Lutong.li
package main

import (
	"github.com/AlexLi-Dev/Go_Basics/webook/internal/middleware"
	"github.com/AlexLi-Dev/Go_Basics/webook/internal/web"
	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	server.Use(middleware.Cors())
	user := web.NewUserHandler()
	user.RegisterRoutes(server)

	if err := server.Run(":8080"); err != nil {
		panic(err)
	}
}
