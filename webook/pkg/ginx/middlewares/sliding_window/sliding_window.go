// Author: Lutong.li
// gin增强redis分布式滑动窗口限流器
package sliding_window

import (
	_ "embed"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/redis/go-redis/v9"
)

//go:embed sliding_window.lua
var luaSource string

// redisaddr="ip:port"
func NewRedisSlidingWindow(redisaddr string) *redisSlidingWindow {
	return &redisSlidingWindow{
		rdb: redis.NewClient(&redis.Options{
			Addr: redisaddr,
			DB:   1,
		}),
		script: redis.NewScript(luaSource), // embed 变量在这里初始化
	}
}

type RedisRateLimiter interface {
	SlidingWindowLimit(window time.Duration, limit int) gin.HandlerFunc
}

type redisSlidingWindow struct {
	rdb    *redis.Client
	script *redis.Script
}

func (r *redisSlidingWindow) SlidingWindowLimit(window time.Duration, limit int) gin.HandlerFunc {
	return func(c *gin.Context) {
		// v1 版本
		//ip := c.ClientIP()
		//key := fmt.Sprintf("rate_limit:%s", ip)
		//
		//now := time.Now()
		//windowStart := now.Add(-window).UnixMilli()
		//nowMs := now.UnixMilli()
		//uniqueVal := fmt.Sprintf("%d-%s", nowMs, c.ClientIP())
		//res, err := r.script.Run(c.Request.Context(), r.rdb, []string{key},
		//	fmt.Sprintf("%d", windowStart), // ← 转 string
		//	fmt.Sprintf("%d", limit),       // ← 转 string
		//	fmt.Sprintf("%d", nowMs),       // ← 转 string
		//	uniqueVal,
		//).Int()

		// v2版本
		ip := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", ip)

		nowMs := time.Now().UnixMilli()
		uniqueVal := fmt.Sprintf("%d-%s", nowMs, ip)

		res, err := r.script.Run(c.Request.Context(), r.rdb, []string{key},
			fmt.Sprintf("%d", window.Milliseconds()),
			fmt.Sprintf("%d", limit),
			fmt.Sprintf("%d", nowMs),
			uniqueVal,
		).Int()

		if err != nil || res == 0 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// 60 秒内最多 100 次请求
//r.Use(SlidingWindowLimit(60*time.Second, 100))

//修订版
/*

package sliding_window

import (
	_ "embed"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

//go:embed sliding_window.lua
var luaSource string

type RedisSlidingWindow struct {
	rdb    *redis.Client
	script *redis.Script
}

func NewRedisSlidingWindow(addr string) *RedisSlidingWindow {
	return &RedisSlidingWindow{
		rdb: redis.NewClient(&redis.Options{
			Addr: addr,
			DB:   0,
		}),
		script: redis.NewScript(luaSource),
	}
}

func (l *RedisSlidingWindow) SlidingWindowLimit(window time.Duration, limit int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", ip)

		now := time.Now()
		windowStart := now.Add(-window).UnixMilli()
		nowMs := now.UnixMilli()
		uniqueVal := fmt.Sprintf("%d-%s", nowMs, ip)

		res, err := l.script.Run(c.Request.Context(), l.rdb, []string{key},
			windowStart,
			limit,
			nowMs,
			uniqueVal,
		).Int()

		if err != nil || res == 0 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}



*/
