// Author: Lutong.li
package failover

import (
	"context"
	"errors"
	"log"

	"github.com/AlexLi-Dev/webook/internal/service/sms"
)

type FailOverSMSService struct {
	svcs []sms.Service
}

func (f *FailOverSMSService) Send(ctx context.Context, tplId string, args []string, numbers ...string) error {
	for _, svc := range f.svcs {
		err := svc.Send(ctx, tplId, args, numbers...)
		if err == nil {
			//发送成功
			return nil
		}
		// 要做好监控
		log.Println(err)
	}
	return errors.New("全部服务商都失败了")
}

func NewFailOverSMSService(svcs []sms.Service) sms.Service {
	return &FailOverSMSService{
		svcs: svcs,
	}
}

func (f *FailOverSMSService) svccount() uint64 {
	return uint64(len(f.svcs))
}
