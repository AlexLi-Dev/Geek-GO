// Author: Lutong.li
package ratelimit

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexLi-Dev/webook/internal/service/sms"
	"github.com/AlexLi-Dev/webook/pkg/ginx/limiter"
)

var errRateLimit = errors.New("已触发限流")

type RateLimitSMSService struct {
	svc     sms.Service
	limiter limiter.Limiter
}

func NewRateLimitSMSService(svc sms.Service, limiter limiter.Limiter) sms.Service {
	return &RateLimitSMSService{
		svc:     svc,
		limiter: limiter,
	}
}

func (s *RateLimitSMSService) Send(ctx context.Context, tplId string, args []string, numbers ...string) error {

	// 加一些新特性
	limited, err := s.limiter.Limit(ctx, "sms:tencent:")
	if err != nil {

		return fmt.Errorf("短信服务判断是否限流出现问题:%w", err)
	}
	if limited {
		return errRateLimit
	}

	err = s.svc.Send(ctx, tplId, args, numbers...)

	//加一些新特性

	return err
}
