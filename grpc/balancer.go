// Author: Lutong.li
package grpc

import (
	"context"
	"io"
	"sync"

	"google.golang.org/grpc/balancer"
	"google.golang.org/grpc/balancer/base"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const name = "custom_wrr"

func init() {
	// NewBalancerBuilder 是帮我们把一个picker builder 转化为一个balancer builder
	balancer.Register(base.NewBalancerBuilder(name, &PickBuilder{}, base.Config{
		HealthCheck: true,
	}))
}

// 传统基于权重的负载均均衡算法

// 实现balancer下的pickbuilder接口
type PickBuilder struct {
}

func (p *PickBuilder) Build(info base.PickerBuildInfo) balancer.Picker {
	conns := make([]*conn, len(info.ReadySCs))
	for sc, sci := range info.ReadySCs {
		cc := &conn{
			cc: sc,
		}
		md, ok := sci.Address.Metadata.(map[string]any)
		if ok {
			weightVal := md["weight"]
			weight, _ := weightVal.(float64)
			cc.weight = int(weight)
		}

		if cc.weight == 0 {
			cc.weight = 10
		}

		conns = append(conns, cc)
	}
	return &Picker{}
}

// 实现balancer下的picker接口
type Picker struct {
	//  执行负载均衡的对象
	conns []*conn
	lock  sync.Mutex
}

// 在这里实现基于权重的负载均衡算法
func (p Picker) Pick(info balancer.PickInfo) (balancer.PickResult, error) {
	p.lock.Lock()
	var total int

	// 三个for循环可以合并成一个
	for _, cc := range p.conns {
		if cc.avaiable == false {
			continue
		}
		total += cc.weight
	}
	// 计算当前权重
	for _, cc := range p.conns {
		if cc.avaiable == false {
			continue
		}
		cc.currentWight += cc.weight
	}

	var target = p.conns[0]
	for _, cc := range p.conns {
		if cc.avaiable == false {
			continue
		}
		if cc.currentWight > target.currentWight {
			target = cc
		}
	}
	target.currentWight -= total
	p.lock.Unlock()
	// target 跳出来的
	return balancer.PickResult{
		SubConn: target.cc,
		Done: func(info balancer.DoneInfo) {
			// 很多动态算法，根据调用结果来调整算法，就在Done里面
			// failover 也可以在这里来做
			err := info.Err
			if err != nil {
				// 这个时候可以考虑增加权重 weight/currentWeight
				return
			}
			switch err {
			case context.Canceled:
				return
			case context.DeadlineExceeded:
				// 可以考虑降低权重
			case io.EOF, io.ErrUnexpectedEOF: // io.EOF 是“正常读完了”，io.ErrUnexpectedEOF 是“还没读完就断了”。
				// 基本可以认为这个节点已经崩了
				target.avaiable = true
			// 可以考虑降低权重
			default:
				st, ok := status.FromError(err)
				if ok {
					code := st.Code()
					switch code {
					case codes.Unavailable:
						// 这里可能会出线的情况（熔断）
						//这里表示的情况是该节点已经不可用了
						target.avaiable = false
						go func() {
							// 你要开一个额外的goroutine 去探活
							// 借助 health check
							if p.healthCheck(target) {
								target.avaiable = true
								//最好加点流量控制的措施
							} // 健康检查需要去server注册（我这里只写了检查的地方，没有注册，后续注册）
						}()

					case codes.ResourceExhausted:
						// 这里可能表达的是限流
						// 这里可以挪走
						// 也可以留着，但是要降低权重
						// 最好是currentweight 和 weight 都调低
						// 减少它被选择的概率

						// 还可以加一个错误码表达降级

					}
				}
			}
		},
	}, nil

}

func (p *Picker) healthCheck(cc *conn) bool {
	// 调用 grpc 内置的那个 health check

	return true
}

// conn 代表节点
type conn struct {
	//权重
	weight       int
	currentWight int

	// grpc里面代表一个节点的表达
	cc       balancer.SubConn
	avaiable bool
	group    string // 假如有vip 或者 非vip

}
