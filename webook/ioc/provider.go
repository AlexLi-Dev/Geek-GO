// Author: Lutong.li
package ioc

import (
	"fmt"
	"time"

	"github.com/AlexLi-Dev/webook/config"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
)

// InitDB 初始化数据库
func InitDB() *gorm.DB {
	//dsn := config.Config.DB.DSN
	//dsntest := viper.GetString("db.mysql.dsn")
	//println("dsn:", dsntest)

	/*另一种写法*/
	type Config struct {
		DSN string `yaml:"dsn"`
	}
	var cfg Config = Config{
		DSN: "webook:123456@tcp(127.0.0.1:13306)/webook?charset=utf8mb4&parseTime=True&loc=Local",
	}
	err := viper.UnmarshalKey("db.mysql", &cfg)
	if err != nil {
		panic(err)
	}
	db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{})
	//db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	if dao.InitTable(db); err != nil {
		panic(err)
	}

	// 监控查询时间
	//db.Callback().Row()

	// 定一个采集指标（todo 后续可以抽象出去）
	vector := prometheus.NewSummaryVec(prometheus.SummaryOpts{
		Namespace:   "webook",
		Subsystem:   "mysql",
		Name:        "sql_exec_time",
		Help:        "sql语句的执行时间(ms)",
		ConstLabels: map[string]string{},
		Objectives: map[float64]float64{
			0.5:   0.01,
			0.75:  0.01,
			0.90:  0.005,
			0.98:  0.002,
			0.99:  0.01,
			0.999: 0.001,
		},
	}, []string{"type", "tabel"})

	//db 接入opentelemetry
	db.Use(tracing.NewPlugin(tracing.WithoutMetrics(), tracing.WithoutQueryVariables())) // 不要记录指标
	// 不要带有查询参数
		
	// 看看sql语句是什么结构
	db.Use(tracing.NewPlugin(tracing.WithDBSystem("webhook"),
		tracing.WithQueryFormatter(func(query string) string {
			// 打印日志
			fmt.Println(query)
			return query
		}),
	))

	// 作用于insert语句
	err = db.Callback().Create().Before("*").
		Register("prometheus_create_before", func(db *gorm.DB) {
			// 真正逻辑的地方
			starttime := time.Now()
			db.Set("start_time", starttime)
		})
	if err != nil {
		panic(err)
	}

	// 可以将callback抽象出来，然后实例化后，放在register("create",mystruct.myfunc())
	err = db.Callback().Create().After("*").
		Register("prometheus_create_after", func(db *gorm.DB) {
			val, _ := db.Get("start_time")
			starttime, ok := val.(time.Time)
			duration := time.Since(starttime)
			if !ok {
				// 可以记录一下日志
				return
			}
			// 准备上报prometheus
			table := db.Statement.Table
			if table == "" {
				table = "unknown"
			}
			vector.WithLabelValues(
				"create",
				table,
			).Observe(float64(duration.Microseconds()))

		})

	return db
}

// InitRedis 初始化 Redis 客户端
func InitRedis() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: config.Config.Rsc.Addr,
	})
}
