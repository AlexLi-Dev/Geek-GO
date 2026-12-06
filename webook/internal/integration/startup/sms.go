// Author: Lutong.li
package startup

import (
	"github.com/AlexLi-Dev/webook/internal/service/sms"
)

func InitSMSService() sms.Service {
	//smsconfig := qq.Config{
	//	config.Config.SMSConfig.FromEmail,
	//	config.Config.SMSConfig.AuthCode,
	//}
	//svc := qq.NewEmailService(smsconfig)
	//limit := ratelimit.NewRedisSlidingWindowLimiter()
	//return ratelimitsms.NewRateLimitSMSService(svc, limit)
	return nil
}
