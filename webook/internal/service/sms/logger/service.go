// Author: Lutong.li
package logger

import (
	"context"

	"github.com/AlexLi-Dev/webook/internal/service/sms"
	"go.uber.org/zap"
)

type Service struct {
	svc sms.Service
}

func (s *Service) Send(ctx context.Context, tplId string, args []string, numbers ...string) error {
	zap.L().Debug("发送短信", zap.String("tplId", tplId), zap.Strings("args", args))
	err := s.svc.Send(ctx, tplId, args)
	if err != nil {
		zap.L().Debug("发送短信出现异常", zap.Error(err))
	}
	return nil
}
