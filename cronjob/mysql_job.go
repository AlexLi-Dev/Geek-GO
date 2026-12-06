// Author: Lutong.li
package cronjob

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"golang.org/x/sync/semaphore"
)

// 执行器的抽象接口
type Executor interface {
	Name() string
	// Exec ctx 是整个任务调度的上下文
	// 当从ctx.done 有信号的时候，就需要考虑结束执行
	// 具体实现来控制
	Exec(ctx context.Context, j DoJob) error
}

type LocalFuncExecutor struct {
	funcs map[string]func(ctx context.Context, j DoJob) error
}

func (l *LocalFuncExecutor) RegisterFuncs(name string, fn func(ctx context.Context, j DoJob) error) {
	l.funcs[name] = fn
}

func (l *LocalFuncExecutor) Name() string {
	return "local"

}

func (l *LocalFuncExecutor) Exec(ctx context.Context, j DoJob) error {
	fn, ok := l.funcs[j.Name]
	if !ok {
		return fmt.Errorf("未知任务，你是否注册了? %s", j.Name)
	}
	return fn(ctx, j)
}

func NewScheduler(svc JobService, l zap.Logger) *Schedule {
	return &Schedule{
		svc:     svc,
		l:       l,
		execs:   make(map[string]Executor),
		limiter: semaphore.NewWeighted(int64(200)),
	}
}

// scheduler调度器
type Schedule struct {
	execs   map[string]Executor
	svc     JobService
	l       zap.Logger
	limiter *semaphore.Weighted // 信号量
}

func (s *Schedule) RegisterExecutor(exec Executor) {
	s.execs[exec.Name()] = exec
}

func (s *Schedule) Schedule(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			// 退出调度循环
			return ctx.Err()
		}
		err := s.limiter.Acquire(ctx, 1)

		// 一次调度的数据库查询时间
		dbctx, cancel := context.WithTimeout(ctx, time.Second)
		j, err := s.svc.Preempt(dbctx)
		cancel()
		if err != nil {
			// 这里不能return，应该继续下一轮
			s.l.Error("抢占式任务失败", zap.Error(err))
		}

		exec, ok := s.execs[j.Executor]
		if !ok {
			// DeBUG的时候最好中断
			// 线上的业务就是重试
			s.l.Error("未找到对应的执行器", zap.String("executor", j.Executor))
			continue
		}

		// 接下来该怎么执行

		// 怎么执行？
		go func() {
			defer func() {
				s.limiter.Release(1)
				err1 := j.CancelFunc()
				if err1 != nil {
					s.l.Error("释放任务失败", zap.Error(err), zap.Int64("job_id", j.Id))
				}
			}()

			// 异步执行，不要阻塞主调度循环
			err1 := exec.Exec(ctx, j)
			if err1 != nil {
				s.l.Error("任务执行失败", zap.Error(err1))
			}
			// 执行完毕之后
			// 执行完毕后
			ctx, cancel = context.WithTimeout(ctx, time.Second)
			defer cancel()
			err1 = s.svc.ResetNextTime(ctx, j)
			if err1 != nil {
				//打印日志
				s.l.Error("设置下一次执行时间失败", zap.Error(err1))
			}
		}()

	}
}
