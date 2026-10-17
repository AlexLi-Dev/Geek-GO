// Author: Lutong.li
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/AlexLi-Dev/webook/internal/domain"
	"github.com/redis/go-redis/v9"
)

var ErrKeyNotExist = redis.Nil //const Nil = RedisError("redis: nil")

type UserCache struct {
	client     redis.Cmdable
	expiration time.Duration
}

/*
A 用到了 B，B一定是接口
A 用到了 B，B一定是A的字段
A 用到了B，A绝对不初始化B，而是外敏接入
*/
func NewUserCache(client redis.Cmdable) *UserCache {
	return &UserCache{client: client}
}

// 只要error为nul，就任务缓存里有数据
// 如果没有数据，就返回一个特定的error

func (cache *UserCache) Get(ctx context.Context, id int64) (domain.User, error) {
	key := cache.key(id)

	// 数据不存在,err = redis.nil
	val, err := cache.client.Get(ctx, key).Bytes()
	if err != nil {
		return domain.User{}, err
	}
	var u domain.User
	err = json.Unmarshal(val, &u)
	return u, err
}

func (cache *UserCache) Set(ctx context.Context, user domain.User) error {
	val, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return cache.client.Set(ctx, "user", val, cache.expiration).Err()

}

func (cache *UserCache) key(id int64) string {
	// user:info:123
	//user_info_123
	//部门_小组_user_info_key

	return fmt.Sprintf("user:info:%d", id)
}
