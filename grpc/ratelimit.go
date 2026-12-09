// Author: Lutong.li
package grpc

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ecodeclub/ekit/queue"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// 计数器算法

type CounterLimiter struct {
	cnt       *atomic.Int32
	threshold int32
}

func (l *CounterLimiter) NewServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		cnt := l.cnt.Add(1)
		defer func() {
			l.cnt.Add(-1)
		}()
		if cnt >= l.threshold {
			// 这里表示拒绝
			return nil, status.Errorf(codes.ResourceExhausted, "too many requests")
		}
		return handler(ctx, req)
	}
}

// 固定窗口
type FixedWindowLimiter struct {
	// 窗口大小
	window time.Duration
	// 上一个窗口起始时间
	lastStart time.Time

	// 当前窗口的请求数量
	cnt int

	// 窗口允许的最大数量
	threshold int

	lock sync.Mutex
}

func (l *FixedWindowLimiter) NewServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		l.lock.Lock()
		defer l.lock.Unlock()

		// 交换窗口
		if now := time.Now(); now.Sub(l.lastStart) > l.window {
			l.lastStart = now
			l.cnt = 1
		}
		l.cnt++
		if l.cnt <= l.threshold {
			l.lock.Unlock()
			return handler(ctx, req)

		}
		return nil, status.Errorf(codes.ResourceExhausted, "too many requests")
	}
}

// 滑动窗口
// 关键点是要维持每一个请求的进入时间
type SlideWindowLimiter struct {
	window time.Duration
	// 请求的时间戳
	queue     queue.PriorityQueue[time.Time]
	lock      sync.Mutex
	threshold int
}

func (l *SlideWindowLimiter) NewServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		now := time.Now()
		l.lock.Lock()
		if l.queue.Len() < l.threshold {
			_ = l.queue.Enqueue(now)
			l.lock.Unlock()
			return handler(ctx, req)
		}
		windowStart := now.Add(-l.window)
		for {
			// 最早的请求
			first, _ := l.queue.Peek()
			if first.Before(windowStart) {
				// 就是删了 first
				_ = l.queue.Dequeue()
			} else {
				// 退出循环
				break
			}
		}
		if l.queue.Len() < l.threshold {
			_ = l.queue.Enqueue(now)
			l.lock.Unlock()
			return handler(ctx, req)
		}
		l.lock.Unlock()
		return nil, status.Errorf(codes.ResourceExhausted, "too many requests")
	}
}

// 令牌桶算法
type TokenBucketLimiter struct {
	ch       *time.Ticker
	buckets  chan struct{}
	interval time.Duration //多久一个令牌
	closeCh  chan struct{}
}

func (l *TokenBucketLimiter) Close() error {
	close(l.closeCh)
	return nil
}

func (l *TokenBucketLimiter) NewServerInterceptor() grpc.UnaryServerInterceptor {
	ticker := time.NewTicker(l.interval)
	go func() {
		for {
			select {
			case <-l.closeCh:
				close(l.buckets)
				return
			case <-ticker.C:
				l.buckets <- struct{}{}
				//发到了桶里面
			default:
				// 桶满了
			}
		}
	}()

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		select {
		case <-l.buckets:
			return handler(ctx, req)
		case <-ctx.Done():
			return nil, ctx.Err() // 这种是没有令牌，就一直等，直到超时
			//default:
			// 没有令牌就不应该柱塞

		}
	}
}
