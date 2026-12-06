// Author: Lutong.li
package middleware

import (
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type MiddlewareCors struct{}

func NewMiddlewareCors() *MiddlewareCors {
	return &MiddlewareCors{}
}

func (mc *MiddlewareCors) Build() gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			// 开发环境：允许所有 localhost
			return strings.HasPrefix(origin, "http://webook:") ||
				strings.HasPrefix(origin, "http://webook:")
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length", "Authorization", "x-jwt-token", "x-refresh-token"},
		AllowCredentials: true, // 必须和 axios 的 withCredentials 对应
		MaxAge:           12 * time.Hour,
	})
}
