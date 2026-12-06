// Author: Lutong.li
package failover

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/AlexLi-Dev/webook/internal/service/sms"
)

type FailOverSMSServiceV2 struct {
	failOverSMSS FailOverSMSService

	idx uint64
}

func (f *FailOverSMSServiceV2) Send(ctx context.Context, tplId string, args []string, numbers ...string) error {
	// 我取下一个节点来作为起始节点
	idx := atomic.AddUint64(&f.idx, 1)
	length := f.failOverSMSS.svccount()
	for i := idx; i < length+idx; i++ {
		err := f.failOverSMSS.svcs[idx].Send(ctx, tplId, args, numbers...)
		switch err {
		case nil:
			return nil
		case context.DeadlineExceeded, context.Canceled:
			return err
		}
	}
	return errors.New("全部服务商失败了")
}

func NewFailOverSMSServiceV2(FailOverSmsS FailOverSMSService, idx uint64) sms.Service {
	return &FailOverSMSServiceV2{
		failOverSMSS: FailOverSmsS,
		idx:          idx,
	}
}
