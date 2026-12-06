// Author: Lutong.li
package tencent

import (
	"context"
	"fmt"

	"github.com/AlexLi-Dev/tkit"
	"github.com/AlexLi-Dev/tkit/slice"
	sms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20210111"
)

type Service struct {
	appId     *string
	signature *string
	client    *sms.Client
	//limiter   ratelimit.Limiter
}

//type ServiceString string
//
//func (s ServiceString) PtrString() *string {
//	str := string(s)
//	return &str
//}

func NewService(client *sms.Client, appId string, signature string) *Service {
	return &Service{
		//appId:     appId.PtrString(),
		appId:     tkit.Toptr[string](appId),
		signature: tkit.Toptr[string](signature),
		client:    client,
		//limiter:   limiter,
	}
}

func (s *Service) Send(ctx context.Context, tplId string, args []string, numbers ...string) error {

	/*
		1.系统错误
		2. 可以限流： 保守策略，你的下游很坑的时候
		3. 可以不限： 你的下游很强，业务可用性要求很高，尽量容错策略


	*/
	/*
		limited, err := s.limiter.Limit(ctx, "sms:tencent:")
		if err != nil {

			return fmt.Errorf("短信服务判断是否限流出现问题:%w", err)
		}
		if limited {
			return fmt.Errorf("触发了限流")
		}
	*/

	req := sms.NewSendSmsRequest()
	req.SmsSdkAppId = s.appId
	req.SignName = s.signature
	req.TemplateId = tkit.Toptr[string](tplId)
	//不够优雅，改个方法看看，要时刻记住 “设计原则”
	//req.PhoneNumberSet = slice.Map[string, *string](numbers, func(index int, value string) *string {
	//	return &value
	//})
	//req.TemplateParamSet = slice.Map[string, *string](args, func(index int, value string) *string {
	//	return &value
	//})
	req.PhoneNumberSet = s.toStringsPtrSlice(numbers)
	req.TemplateParamSet = s.toStringsPtrSlice(args)

	resp, err := s.client.SendSms(req)
	if err != nil {
		return err
	}
	for _, status := range resp.Response.SendStatusSet {
		if status.Code == nil || *(status.Code) != "OK" || *(status.Code) != "Ok" {
			return fmt.Errorf("发送失败,code:%s,原因:%s", *status.Code, *status.Message)
		}
	}
	return nil
}

func (s *Service) toStringsPtrSlice(src []string) []*string {
	return slice.Map[string, *string](src, func(index int, value string) *string {
		return &value
	})
}
