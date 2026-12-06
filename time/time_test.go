// Author: Lutong.li
package time

import (
	"fmt"
	"testing"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/stretchr/testify/require"
)

func TestTimer(t *testing.T) {
	// timer 定时器
	tm := time.NewTimer(time.Second)
	defer tm.Stop()
	go func() {
		<-tm.C
		fmt.Println("timer expired")
	}()

	time.Sleep(time.Second * 2)
}

func TestTicker(t *testing.T) {
	// 这是触发器，等间隔循环
	tm := time.NewTicker(time.Second)
	defer tm.Stop()
	go func() {
		for now := range tm.C {
			fmt.Println(now, "every 1 second")
		}
	}()

	time.Sleep(time.Second * 10)
}

func TestCrontime(t *testing.T) {
	cronexpr := cron.New(cron.WithSeconds())

	id, err := cronexpr.AddJob("@every 1s", JobFunc(func() {
		t.Log("hello world")
	}))
	require.NoError(t, err)
	t.Log(id)
	// 调度运行
	cronexpr.AddFunc("@every 3s", func() {
		t.Log("hello world")
	})

	cronexpr.Start()
	// 假装我们运行一段时间
	time.Sleep(time.Second * 10)
	// 停止任务
	ctx := cronexpr.Stop()
	// 等待任务结束
	<-ctx.Done()
}

type JobFunc func()

func (j JobFunc) Run() {
	fmt.Println("hello world")
}
