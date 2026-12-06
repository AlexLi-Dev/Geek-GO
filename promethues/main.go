// Author: Lutong.li
package main

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	Vector()
	Counter()
	Gauge()
	Histogram()
	Summary()
	http.Handle("/metrics", promhttp.Handler())
	http.ListenAndServe(":8081", nil)

}

func Counter() {
	counter := prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "my_namespace",
		Help:      "my_subsystem",
		Name:      "test_count",
	})
	prometheus.MustRegister(counter)
	counter.Inc()  // +1
	counter.Add(2) // 必须是正数
}

func Gauge() {
	gauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: "my_namespace",
		Help:      "my_subsystem",
		Name:      "test_gauge",
	})
	prometheus.MustRegister(gauge)

	gauge.Set(12)
	gauge.Add(2)
	gauge.Add(3)
	gauge.Sub(-3)
}

func Histogram() {
	hist := prometheus.NewHistogram(prometheus.HistogramOpts{
		Namespace: "my_namespace",
		Subsystem: "my_subsystem",
		Name:      "test_histogram",
		Buckets:   []float64{10, 20, 30, 40, 50, 60},
	})
	prometheus.MustRegister(hist)
	hist.Observe(43)
	hist.Observe(51)

}

func Summary() {
	s := prometheus.NewSummary(prometheus.SummaryOpts{
		Namespace: "my_namespace",
		Subsystem: "my_subsystem",
		Name:      "test_summary",
		Objectives: map[float64]float64{
			0.5:   0.01,
			0.75:  0.01,
			0.90:  0.005,
			0.98:  0.002,
			0.99:  0.01,
			0.999: 0.001,
		},
	})
	// key 是百分比，value是误差，比如说0.5-0.01
	// 那么就是0.49-0.51之间
	prometheus.MustRegister(s)
	s.Observe(12)
	s.Observe(10.3)
	//Summary 的 {quantile="0.5"} 10.3 表示“已观测值中 50% 分位是 10.3”，sum=22.3、count=2 说明你只观测了 2 个值（很可能是 10.3 和 12.0）；P75 以上全是 12 是因为样本太少，分位数退化了，不是错误。 要看有意义的分布，多观测一些数据；要跨实例聚合分位数，用 Histogram 而不是 Summary。
}

func Vector() {
	summaryVec := prometheus.NewSummaryVec(prometheus.SummaryOpts{
		Namespace: "my_namespace",
		Subsystem: "my_subsystem",
		Name:      "test_summary_vector",
		ConstLabels: prometheus.Labels{
			"server":  "localhost:9091",
			"env":     "test",
			"appname": "test_app",
		},
		Help: "the statics info for http requests",
	}, []string{"pattern", "method", "status"})

	// 关键：注册到默认注册表
	prometheus.MustRegister(summaryVec)

	summaryVec.WithLabelValues(
		"/user/:id",
		"POST",
		"200").Observe(128)
	//128 就是你 Observe(128) 传进去的那个数字，原样累加。它代表“你观测到的一个具体数值”，比如一次请求耗时 128 毫秒、一次响应大小 128 字节、一次队列长度 128。Summary 不关心这个数字的业务含义，它只负责累加和计数。
}
