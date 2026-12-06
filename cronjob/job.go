// Author: Lutong.li
package cronjob

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type JobService interface {
	// 抢占
	Preempt(ctx context.Context) (DoJob, error)
	ResetNextTime(ctx context.Context, job DoJob) error
}

type cronJobService struct {
	repo            PreemptJobRepository
	refreshinterval time.Duration
	l               zap.Logger
}

func (p *cronJobService) Preempt(ctx context.Context) (DoJob, error) {
	for {
		j, err := p.repo.Preempt(ctx)
		// 续约流程

		// 续约的第一种方式
		//ch := make(chan struct{})
		//go func() {
		//	// 在这里续约
		//	ticker := time.NewTicker(p.refreshinterval)
		//
		//	for {
		//		select {
		//		case <-ticker.C:
		//			p.refresh(j.Id)
		//		case <-ch:
		//			return
		//		}
		//	}
		//}()

		// 续约的第二种方式
		ticker := time.NewTicker(p.refreshinterval)
		go func() {
			for range ticker.C {
				p.refresh(j.Id)
			}
		}()

		// 你抢占之后，你一直抢占着的吗？
		// 你要考虑一个释放的问题
		j.CancelFunc = func() error {
			ticker.Stop()
			/*
				你可能想的是“我更新了 status 和 version，事务提交了，锁不就释放了吗？”——那是数据库行锁的释放，不是任务所有权的释放。
				行锁在 UPDATE 语句执行完、事务提交后就释放了，其他节点可以立刻再 UPDATE 同一行。
				但任务的业务状态还是 running，它不在“可被抢占”的池子里。调度器要能重新调度它，必须有人把它的 status 改回 waiting，并设置下一次的 next_time。
			*/
			ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
			defer cancel()
			return p.repo.Release(ctx, j)
		}
		return j, err
	}
}

func (p *cronJobService) ResetNextTime(ctx context.Context, job DoJob) error {
	next := job.NextTime()
	if next.IsZero() {
		//没有下一次了
		return p.repo.Stop(ctx, job)
	}

	return p.repo.UpdateNextTime(ctx, job.Id, int64(next))
}

func (p *cronJobService) refresh(id int64) {
	// 如何续约？
	//			更行一下更行时间就可以了
	// 比如说我们的续约失败逻辑就是：处于running状态，但是更行时间在三分钟以前，就证明没有续约
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := p.repo.UpdateUtime(ctx, id)
	if err != nil {
		p.l.Error("failed to update time", zap.Error(err), zap.Int64("job_id", id))
	}

}
