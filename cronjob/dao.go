// Author: Lutong.li
package cronjob

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

type JobDao interface {
	Preempt(ctx context.Context) (Job, error)
	Release(ctx context.Context, job Job) error
	UpdateUtime(ctx context.Context, id int64) error
	UpdateNextTime(ctx context.Context, id int64, NextTime int64) error
	Stop(ctx context.Context, id int64) error
}

const (
	jobStatusPreempted = iota
	jobStatusPending
	jobStatusWaiting
	jobStatusRunning
	jobStatusSucceeded
	jobStatusFailed
	jobStatusCancelled
	jobStatusPaused
	jobStatusStopped
	jobStatusUnknown
)

type Job struct {
	Id  int64 `gorm:"primary_key,auto_increment"`
	Cfg string
	// 哪些任务可以抢？哪些任务已经被人占着，哪些任务永远不会被运行
	Status int

	// 定时任务需要知道下次调度时间，来判断是否已经到时间？NextTime 下一次调度的时间
	NextTime int64
	version  int64
	Ctime    int64
	Utime    int64
}
type GORMJobDAO struct {
	db *gorm.DB
}

func (g *GORMJobDAO) Preempt(ctx context.Context) (Job, error) {
	now := time.Now()
	var j Job
	err := g.db.Where("status = ? AND next_time <= ? ", jobStatusWaiting, now).
		Order("next_time ASC").
		First(&j).Error
	// 你找到了，可以抢占的
	// 找到之后你要干嘛？你要抢占
	if err != nil {
		return Job{}, err
	}

	//res := g.db.WithContext(ctx).Where("id=? AND status = ?", j.Id, jobStatusWaiting).Updates(map[string]any{
	//	"status": jobStatusRunning,
	//	"Utime":  now,
	//})

	// 这样写就是参考mvvc的方式，解决并发问题
	res := g.db.WithContext(ctx).Model(&Job{}).Where("id=? AND version = ?", j.Id, j.version).Updates(map[string]any{
		"status":  jobStatusRunning,
		"utime":   now,
		"version": j.version + 1,
	})

	if res.Error != nil {
		return Job{}, res.Error
	}

	if res.RowsAffected == 0 {
		return Job{}, errors.New("no job preempted")
	}

	j.Status = jobStatusRunning
	j.Utime = now.Unix()
	j.version++

	return j, nil

}

func (g *GORMJobDAO) Release(ctx context.Context, job Job) error {
	return g.db.WithContext(ctx).
		Where("id = ? AND status = ? AND version =? ", job.Id, jobStatusRunning, job.version).
		Updates(map[string]any{
			"status":    jobStatusWaiting,
			"utime":     time.Now().Unix(),
			"next_time": job.NextTime,
			"version":   job.version + 1,
		}).Error
}

func (g *GORMJobDAO) UpdateUtime(ctx context.Context, id int64) error {
	now := time.Now()
	return g.db.WithContext(ctx).Where("id = ?", id).Update("nexttime", now.Unix()).Error
}

func (g *GORMJobDAO) UpdateNextTime(ctx context.Context, id int64, NextTime int64) error {
	return g.db.WithContext(ctx).Where("id = ?", id).Update("Nexttime", NextTime).Error
}

func (g *GORMJobDAO) Stop(ctx context.Context, id int64) error {
	now := time.Now()
	return g.db.WithContext(ctx).Where("id = ?", id).Updates(map[string]any{
		"status": jobStatusStopped,
		"utime":  now.Unix(),
	}).Error
}
