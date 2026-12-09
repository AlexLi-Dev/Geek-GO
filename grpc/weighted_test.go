// Author: Lutong.li

// 平滑加权轮训算法
package grpc

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"
	"testing"
)

type Node struct {
	name          string
	weight        int
	currentWeight int
}

func (n *Node) Invoke() {
	log.Printf("%s server is invoke", n.name)
}

type Balancer struct {
	lock  sync.Mutex
	nodes []*Node
	t     *testing.T
}

func (b *Balancer) pick(nodes []*Node) *Node {
	b.lock.Lock()
	defer b.lock.Unlock()
	// 总权重
	var total = 0
	for _, n := range nodes {
		total += n.weight
	}
	// 更新当前权重
	for _, n := range nodes {
		n.currentWeight += n.weight
	}
	var target *Node
	for _, n := range nodes {
		if target == nil || n.currentWeight > target.currentWeight {
			target = n
		}
	}
	b.t.Log("选中了", target)
	target.currentWeight -= total
	b.t.Log("选中的节点的", target)
	return target
}

func (b *Balancer) dumpNode(nodes []*Node) string {
	var s strings.Builder
	s.WriteString("[")
	for i, n := range nodes {
		if i > 0 {
			s.WriteString(", ")
		}
		s.WriteString(fmt.Sprintf("%+v", *n))
	}
	s.WriteString("]")
	return s.String()
}

func TestSmoothWRR(t *testing.T) {
	balancer := &Balancer{t: t}
	nodes := []*Node{
		{name: "1号服务器", weight: 10, currentWeight: 10},
		{name: "2号服务器", weight: 20, currentWeight: 20},
		{name: "3号服务器", weight: 30, currentWeight: 30},
	}
	for i := 0; i < 6; i++ {
		t.Log(fmt.Sprintf("第%d 请求挑选前，node name: %v", i, balancer.dumpNode(nodes)))
		target := balancer.pick(nodes)
		target.Invoke()
		t.Log(fmt.Sprintf("第%d 请求挑选后，node name: %v", i, balancer.dumpNode(nodes)))
	}
}

// 加权随机算法
func (b *Balancer) Randompick(nodes ...*Node) *Node {
	total := 60
	//
	r := rand.Int31n(int32(total))
	for _, n := range nodes {
		r -= int32(n.weight)
		if r <= 0 {
			return n
		}
	}
	panic("错误")
}
