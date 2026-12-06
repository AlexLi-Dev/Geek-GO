// Author: Lutong.li
package redisx

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

type PrometheusRedisHook struct {
	redis.Hook
	// 记录命令耗时，按命令名分组
	cmdDuration *prometheus.HistogramVec
	// 记录命令错误数，按命令名分组
	cmdErrors *prometheus.CounterVec
}

func Use(client *redis.Client) {
	/*
		type Hook interface {
			DialHook(next DialHook) DialHook
			ProcessHook(next ProcessHook) ProcessHook  // 执行redis普通命令的时候哦，会调用这个方法
			ProcessPipelineHook(next ProcessPipelineHook) ProcessPipelineHook // 执行pipeline的时候，会调用这个方法
		}
	*/
	hook := NewPrometheusRedisHook()
	client.AddHook(hook)
}
func NewPrometheusRedisHook() *PrometheusRedisHook {
	hook := &PrometheusRedisHook{
		cmdDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "myapp",
			Subsystem: "redis",
			Name:      "cmd_duration_seconds",
			Help:      "Redis command duration in seconds",
			Buckets:   []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1},
		}, []string{"cmd", "status"}),
		cmdErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "myapp",
			Subsystem: "redis",
			Name:      "cmd_errors_total",
			Help:      "Total number of Redis command errors",
		}, []string{"cmd"}),
	}
	// 注意：只注册一次，不要重复调用 NewPrometheusRedisHook 导致重复注册
	prometheus.MustRegister(hook.cmdDuration, hook.cmdErrors)
	return hook
}

func (rp *PrometheusRedisHook) DialHook(next redis.DialHook) redis.DialHook {
	return next
}

func (rp *PrometheusRedisHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmd)
		defer func() {
			status := "success"
			if err != nil && err != redis.Nil {
				status = "error"
				rp.cmdErrors.WithLabelValues(cmd.Name()).Inc()
			}
			rp.cmdDuration.WithLabelValues(cmd.Name(), status).Observe(time.Since(start).Seconds())
		}()
		return err
	}
}
