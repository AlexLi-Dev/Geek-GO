// Author: Lutong.li
package cronjob

import (
	"time"

	"github.com/robfig/cron/v3"
)

type DoJob struct {
	Id       int64
	Name     string
	Executor string
	// 通用任务的抽象，我们也不知道任务的具体细节，所以就搞一个cfg
	Cfg  string
	Cron string

	CancelFunc func() error
}

var parser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

// NextTime
func (j DoJob) NextTime() defint64 {
	schedule, _ := parser.Parse(j.Cron)
	next := schedule.Next(time.Now()).Unix()
	return defint64(next)
}

type defint64 int64

func (d defint64) IsZero() bool {
	if d == 0 {
		return true
	}
	return false
}
