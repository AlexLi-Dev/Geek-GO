// Author: Lutong.li
package cache

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ErrCodeSendTooMany  = errors.New("发送太频繁")
	ErrSystem           = errors.New("系统错误")
	ErrCodeVerifyFailed = errors.New("验证码错误")
	ErrCodeMaxAttempts  = errors.New("验证码错误次数过多，请重新获取")
	ErrCodeExpired      = errors.New("验证码已过期")
	ErrCodeUnknown      = errors.New("未知的验证码校验状态")
)

//go:embed lua/setCodeScript.lua
var setCodeScript string

//go:embed lua/verify_code.lua
var luaVerifyCode string

type CodeCache interface {
	Verify(ctx context.Context, biz string, phone string, expectedCode string) (bool, error)
	Set(ctx context.Context, biz, phone, code string) error
}
type RedisCodeCache struct {
	client     redis.Cmdable
	expiration time.Duration
}

/*
A 用到了 B，B一定是接口
A 用到了 B，B一定是A的字段
A 用到了B，A绝对不初始化B，而是外敏接入
*/
func NewCodeCache(client redis.Cmdable) CodeCache {
	return &RedisCodeCache{client: client}
}

func (c *RedisCodeCache) Verify(ctx context.Context, biz string, phone string, expectedCode string) (bool, error) {
	// 1. 执行 Lua 脚本
	res, err := c.client.Eval(ctx, luaVerifyCode, []string{c.key(biz, phone)}, expectedCode).Int()
	fmt.Println(res, err)
	if err != nil {
		return false, err // 系统级错误（比如网络故障）
	}

	// 2. 根据 Lua 脚本的返回值判断
	switch res {
	case 1:
		return true, nil // 验证成功
	case 0:
		return false, ErrCodeVerifyFailed // 验证失败，返回具体的业务错误
	case -1:
		return false, ErrCodeMaxAttempts
	case -2:
		return false, ErrCodeExpired
	default:
		return false, ErrCodeUnknown
	}
}

// ctx, biz, phone, code
func (c *RedisCodeCache) Set(ctx context.Context, biz, phone, code string) error {
	res, err := c.client.Eval(ctx, setCodeScript, []string{c.key(biz, phone)}, code).Int()
	if err != nil {
		return err
	}
	switch res {
	case 0:
		// 毫无问题
		return nil
	case -1:
		//发送太频繁
		return ErrCodeSendTooMany
	case -2:
		//系统错误
		return ErrSystem
	default:
		return ErrCodeUnknown
	}
}

func (c *RedisCodeCache) key(biz string, phone string) string {
	return fmt.Sprintf("phone_code:%s:%s", biz, phone)
}
