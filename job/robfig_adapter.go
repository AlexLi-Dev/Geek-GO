// Author: Lutong.li
package job

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.uber.org/zap"
)

type RankingJobAdapter struct {
	j Job
	l zap.Logger
	p prometheus.Summary
}

func NewRankingJobAdapter(j Job, l zap.Logger) *RankingJobAdapter {
	p := promauto.NewSummary(prometheus.SummaryOpts{
		Name: "cron_job",
		ConstLabels: map[string]string{
			"name": j.Name(),
		},
	})

	return &RankingJobAdapter{j: j, l: l}
}

func (r *RankingJobAdapter) Run() {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		r.p.Observe(float64(duration))
	}()

	err := r.j.Run()
	if err != nil {
		r.l.Debug("job run", zap.Error(err), zap.String("job", r.j.Name()))
	}
}
