// Author: Lutong.li
package context

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

type key1 struct{}

func TestContext(T *testing.T) {
	ctx := context.WithValue(context.Background(), "key", "value")
	value := ctx.Value("key")
	T.Log(value)
	ctx = context.WithValue(ctx, "key2", "value2")
	T.Log(ctx)

	// 官方推荐这种写法，但是感觉很无聊
	// 用 key1{} 这种未导出的自定义类型，别的包根本构造不出同样的 key（因为类型不可见），冲突概率降到零。
	ctx = context.WithValue(ctx, key1{}, "value3")
	value = ctx.Value(key1{})
	T.Log(value)
}

func TestContext_Cancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // 是为了防止goroutine泄漏，那么goroutine泄漏就会导致内存泄漏，尽可能的，谁创建，谁取消
	go func() {
		select {
		case <-ctx.Done():
			fmt.Println("取消")
		case <-time.After(100 * time.Second):
			fmt.Println("超时")
		}
	}()
	t.Log(ctx)
	ctx, cancel = context.WithTimeout(ctx, time.Second)
	defer cancel()
	ctx, cancel = context.WithDeadline(ctx, time.Now().Add(time.Second))
	defer cancel()

	// 设定一个 5 秒后的截止时间，并指定超时原因
	deadline := time.Now().Add(5 * time.Second)
	causeErr := errors.New("调用下游服务超时")
	ctx, cancel = context.WithDeadlineCause(context.Background(), deadline, causeErr) // 用于附带设置超时的原因
	defer cancel()

	//区分取消的原因
	//ctx.Err() == context.Canceled
	//ctx.Err() == context.DeadlineExceeded

}

func TestSubContext(t *testing.T) {
	ctx, cancle0 := context.WithCancel(context.Background())
	subCtx, _ := context.WithCancel(ctx)

	go func() {
		time.Sleep(time.Second * 3)
		cancle0()
	}()

	go func() {
		t.Log("等待信息")
		<-subCtx.Done()
		t.Log("处理完成")
	}()
	time.Sleep(time.Second * 10)
	cancle0()
}
