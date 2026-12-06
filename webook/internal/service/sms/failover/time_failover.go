// Author: Lutong.li
package failover

import (
	"context"
	"sync/atomic"

	"github.com/AlexLi-Dev/webook/internal/service/sms"
)

type TimeFailoverSMSService struct {
	svcs []sms.Service
	idx  int32
	//连续超时的个数
	cnt int32
	// 连续超时超过过这个值，就切换
	threshold int32
}

func (t *TimeFailoverSMSService) Send(ctx context.Context, tplId string, args []string, numbers ...string) error {
	idx := atomic.LoadInt32(&t.idx)
	cnt := atomic.LoadInt32(&t.cnt)
	var newIdex int32
	if cnt >= t.threshold {
		newIdex = (idx + 1) % int32(len(t.svcs))
		if atomic.CompareAndSwapInt32(&t.idx, idx, newIdex) {
			// idx成功更新值，+1
			atomic.StoreInt32(&t.cnt, 0)
		}
		// else 也就是被另外的goroutine换了
		idx = atomic.LoadInt32(&t.idx)
	}

	err := t.svcs[idx].Send(ctx, tplId, args, numbers...)
	switch err {
	case nil:
		atomic.StoreInt32(&t.cnt, 0)
	case context.DeadlineExceeded:
		atomic.AddInt32(&t.cnt, 1)
	default:
		// 不知道什么错误，你可换下一个，超时控制、可能是偶发、我尽量试试、非超时就下一个
		return err
	}
	return err
}

func NewTimeFailoverSMSServicesvcs(svcs []sms.Service, cnt int32, idx int32, threshold int32) sms.Service {
	return &TimeFailoverSMSService{
		cnt:       cnt,
		svcs:      svcs,
		idx:       idx,
		threshold: threshold,
	}
}
