// Author: Lutong.li
package metrics

import (
	"context"
	"time"

	"github.com/AlexLi-Dev/webook/internal/service/sms"
	"github.com/prometheus/client_golang/prometheus"
)

type PrometheusDecorator struct {
	svc    sms.Service
	vector *prometheus.SummaryVec
}

func NewPrometheusDecorator(svc sms.Service) *PrometheusDecorator {
	vector := prometheus.NewSummaryVec(prometheus.SummaryOpts{
		Namespace: "my_namespace",
		Subsystem: "webook",
		Name:      "sms_reso_time",
		Help:      "统计sms服务的性能数据",
		Objectives: map[float64]float64{
			0.5:   0.01,
			0.75:  0.01,
			0.90:  0.005,
			0.98:  0.002,
			0.99:  0.01,
			0.999: 0.001},
	}, []string{"biz"})
	prometheus.MustRegister(vector)
	return &PrometheusDecorator{
		svc:    svc,
		vector: vector,
	}
}
func (p *PrometheusDecorator) Send(ctx context.Context,
	biz string, args []string, Numbers ...string) error {
	startTime := time.Now()
	defer func() {
		p.vector.WithLabelValues(biz).Observe(float64(time.Since(startTime).Milliseconds()))
	}()
	return p.svc.Send(ctx, biz, args, Numbers...)
}
