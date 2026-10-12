// Author: Lutong.li
package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func helloworld(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello World",
	})
}

func main() {
	g := gin.Default()
	// 开启方法不允许处理，NoMethod 才会生效
	g.HandleMethodNotAllowed = true

	v1 := g.Group("/api/v1")
	{
		v1.GET("/hello", helloworld)

		v1.GET("/hello/:name", func(c *gin.Context) {
			name := c.Param("name")
			c.JSON(http.StatusOK, gin.H{
				"name": name,
			})
		})
		v1.GET("/hello/:name/v1/:age", func(c *gin.Context) {
			name := c.Param("name")
			age := c.Param("age")
			c.JSON(http.StatusOK, gin.H{
				"name": name,
				"age":  age,
			})
		})

		v1.GET("/h/*.html", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Hello World" + c.Request.URL.Path,
			})
		})

		v1.GET("/h2/*path", func(c *gin.Context) {
			fmt.Println()
			fmt.Println(strings.Split(c.Param("path"), "/"))

			c.JSON(http.StatusOK, gin.H{
				"message": c.Request.URL.Path,
			})
		})

		v1.GET("/h3/c", func(c *gin.Context) {
			id := c.Query("id")
			c.JSON(http.StatusOK, gin.H{
				"id": id,
			})
		})

	}
	// 路径匹配但方法不对时触发
	g.NoMethod(func(c *gin.Context) {
		c.JSON(405, gin.H{
			"code":    405,
			"message": "方法不允许: " + c.Request.Method,
		})
	})

	g.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"code":    404,
			"message": "路由不存在: " + c.Request.URL.Path,
		})
	})

	go func() {
		if err := g.Run(":8081"); err != nil {
			panic(err)
		}
	}()
	if err := g.Run(":8080"); err != nil {
		panic(err)
	}
}
