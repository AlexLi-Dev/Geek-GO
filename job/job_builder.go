// Author: Lutong.li
package job

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

type CronjobBuilder struct {
	p *prometheus.SummaryVec
	l *zap.Logger
}

func NewCronjobBuilder() *CronjobBuilder {
	summary := prometheus.NewSummaryVec(prometheus.SummaryOpts{
		Name: "cron",
	}, []string{"name"})
	return &CronjobBuilder{
		p: summary,
		l: zap.NewNop(),
	}
}

func (b *CronjobBuilder) Build(job Job) cron.Job {
	name := job.Name()
	return cronJobFuncAdapter(func() error {
		start := time.Now()
		b.l.Debug("任务开始", zap.String("job name", name))
		defer func() {
			duration := time.Since(start).Milliseconds()
			b.p.WithLabelValues(name).Observe(float64(duration))
			b.l.Debug("任务结束", zap.String("job name", name))
		}()
		err := job.Run()
		if err != nil {
			b.l.Error("job run failed", zap.Error(err))
		}
		return err
	})
}

type cronJobFuncAdapter func() error

func (f cronJobFuncAdapter) Run() {
}
