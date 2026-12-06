// Author: Lutong.li
package auth

import (
	"context"

	"github.com/AlexLi-Dev/webook/internal/service/sms"
)

type SMSAuthService struct {
	svc sms.Service
	key string
}

// send发送,其中biz必须是线下申请的一个代表业务方的token
func (s *SMSAuthService) Send(ctx context.Context, tplId string, args []string, numbers ...string) error {

	// 增加解析token到步骤

	return s.svc.Send(ctx, tplId, args, numbers...)
}
